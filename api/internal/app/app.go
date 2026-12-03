package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	ssov1 "shared/pkg/proto/sso/v1"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	adapters_sso "github.com/qury53/GC_learn/api/internal/adapters/sso"
	service_sso "github.com/qury53/GC_learn/api/internal/service/sso"
	transport_sso "github.com/qury53/GC_learn/api/internal/transport/sso"
	"github.com/qury53/GC_learn/platform/logger"
	"google.golang.org/grpc"
)

type App struct {
	httpServer *http.Server
	logger     *logger.Logger
	ssoConn    *grpc.ClientConn
}

func NewApp(
	log *logger.Logger,
	config *Config,
	ssoConn *grpc.ClientConn,
) *App {
	httpAddr := config.HTTP_port

	ssoProtoClient := ssov1.NewAuthServiceClient(ssoConn)
	ssoAdapter := adapters_sso.NewGRPCClient(ssoProtoClient, log)
	ssoService := service_sso.NewAuthService(ssoAdapter, log)
	ssoHandler := transport_sso.NewAuthHandler(ssoService, log)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(middleware.CleanPath)
	r.Use(middleware.Compress(5))

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", ssoHandler.Register)
		r.Post("/login", ssoHandler.Login)
		r.Post("/logout", ssoHandler.Logout)
		r.Post("/refresh", ssoHandler.Refresh)
		r.Post("/verify-email", ssoHandler.VerifyEmail)

		r.Group(func(r chi.Router) {
			r.Get("/oauth/connect", ssoHandler.GetOAuthConnectUrl)
			r.Get("/oauth/callback", ssoHandler.HandleOAuthCallback)
		})
	})

	srv := &http.Server{Addr: httpAddr, Handler: r}

	return &App{
		httpServer: srv,
		logger:     log,
		ssoConn:    ssoConn,
	}
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("starting HTTP server", slog.String("addr", a.httpServer.Addr))
		if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		a.logger.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
			a.logger.Error("shutdown error", slog.Any("error", err))
		}
		if err := a.ssoConn.Close(); err != nil {
			a.logger.Error("close sso conn", slog.Any("error", err))
		}

		a.logger.Info("HTTP server stopped")

	case err := <-errCh:
		return err
	}

	return nil
}
