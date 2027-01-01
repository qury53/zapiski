package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	agentv1 "shared/pkg/proto/agent/v1"
	goalv1 "shared/pkg/proto/goal/v1"
	ssov1 "shared/pkg/proto/sso/v1"
	userv1 "shared/pkg/proto/user/v1"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	adapters_breaker "github.com/qury53/GC_learn/api/internal/adapters/breaker"
	adapters_chat "github.com/qury53/GC_learn/api/internal/adapters/chat"
	adapters_document "github.com/qury53/GC_learn/api/internal/adapters/document"
	adapters_goal "github.com/qury53/GC_learn/api/internal/adapters/goal"
	adapters_notes "github.com/qury53/GC_learn/api/internal/adapters/notes"
	adapters_quiz "github.com/qury53/GC_learn/api/internal/adapters/quiz"
	adapters_sso "github.com/qury53/GC_learn/api/internal/adapters/sso"
	adapters_user "github.com/qury53/GC_learn/api/internal/adapters/user"
	service_chat "github.com/qury53/GC_learn/api/internal/service/chat"
	service_document "github.com/qury53/GC_learn/api/internal/service/document"
	service_goal "github.com/qury53/GC_learn/api/internal/service/goal"
	service_notes "github.com/qury53/GC_learn/api/internal/service/notes"
	service_quiz "github.com/qury53/GC_learn/api/internal/service/quiz"
	service_sso "github.com/qury53/GC_learn/api/internal/service/sso"
	service_user "github.com/qury53/GC_learn/api/internal/service/user"
	transport_chat "github.com/qury53/GC_learn/api/internal/transport/chat"
	transport_document "github.com/qury53/GC_learn/api/internal/transport/document"
	transport_goal "github.com/qury53/GC_learn/api/internal/transport/goal"
	transport_notes "github.com/qury53/GC_learn/api/internal/transport/notes"
	transport_quiz "github.com/qury53/GC_learn/api/internal/transport/quiz"
	transport_sso "github.com/qury53/GC_learn/api/internal/transport/sso"
	transport_user "github.com/qury53/GC_learn/api/internal/transport/user"
	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/riandyrn/otelchi"
	"google.golang.org/grpc"
)

type App struct {
	httpServer *http.Server
	logger     *logger.Logger
	ssoConn    *grpc.ClientConn
	agentConn  *grpc.ClientConn
	goalConn   *grpc.ClientConn
	userConn   *grpc.ClientConn
}

func NewApp(
	log *logger.Logger,
	config *Config,
	ssoConn *grpc.ClientConn,
	agentConn *grpc.ClientConn,
	goalConn *grpc.ClientConn,
	userConn *grpc.ClientConn,
) *App {
	httpAddr := config.HTTP_port

	ssoClientConn := adapters_breaker.NewConn(ssoConn, "sso", log)
	agentClientConn := adapters_breaker.NewConn(agentConn, "agent", log)
	goalClientConn := adapters_breaker.NewConn(goalConn, "goal", log)
	userClientConn := adapters_breaker.NewConn(userConn, "user", log)

	ssoProtoClient := ssov1.NewAuthServiceClient(ssoClientConn)
	ssoAdapter := adapters_sso.NewGRPCClient(ssoProtoClient, log)
	ssoService := service_sso.NewAuthService(ssoAdapter, log)
	ssoHandler := transport_sso.NewAuthHandler(ssoService, log)

	quizProtoClient := agentv1.NewQuizServiceClient(agentClientConn)
	quizAdapter := adapters_quiz.NewQuizClient(quizProtoClient, log)
	quizService := service_quiz.NewQuizService(quizAdapter, log)
	quizHandler := transport_quiz.NewQuizTransport(quizService, log)

	notesProtoClient := agentv1.NewNoteServiceClient(agentClientConn)
	notesAdapter := adapters_notes.NewNoteClient(notesProtoClient, log)
	notesService := service_notes.NewNoteService(notesAdapter, log)
	notesHandler := transport_notes.NewNoteTransport(notesService, log)

	documentProtoClient := agentv1.NewDocumentServiceClient(agentClientConn)
	documentAdapter := adapters_document.NewDocumentClient(documentProtoClient, log)
	documentService := service_document.NewDocumentService(documentAdapter, log)
	documentHandler := transport_document.NewDocumentTransport(documentService, log)

	chatProtoClient := agentv1.NewAgentServiceClient(agentClientConn)
	chatAdapter := adapters_chat.NewChatClient(chatProtoClient, log)
	chatService := service_chat.NewChatService(chatAdapter, log)
	chatHandler := transport_chat.NewChatTransport(chatService, log)

	goalProtoClient := goalv1.NewGoalServiceClient(goalClientConn)
	goalAdapter := adapters_goal.NewGoalClient(goalProtoClient, log)
	goalService := service_goal.NewGoalService(goalAdapter, log)
	goalHandler := transport_goal.NewGoalTransport(goalService, log)

	userProtoClient := userv1.NewUserClient(userClientConn)
	userAdapter := adapters_user.NewUserClient(userProtoClient, log)
	userService := service_user.NewUserService(userAdapter, log)
	userHandler := transport_user.NewUserTransport(userService, log)

	authConfig := auth.NewConfigMust()
	authValidator := auth.NewValidator(authConfig.Secret, authConfig.Issuer)

	r := chi.NewRouter()
	r.Use(otelchi.Middleware("api",
		otelchi.WithChiRoutes(r),
		otelchi.WithFilter(func(req *http.Request) bool {
			return strings.HasPrefix(req.URL.Path, "/api/")
		}),
	))
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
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
			r.Post("/oauth/connect", ssoHandler.GetOAuthConnectUrl)
			r.Get("/oauth/callback", ssoHandler.HandleOAuthCallback)
		})
	})

	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		for _, candidate := range []string{"./web/dist", "./web", "/app/web"} {
			if _, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil {
				webDir = candidate
				break
			}
		}
	}

	if webDir != "" {
		fileServer := http.FileServer(http.Dir(webDir))
		indexFile := filepath.Join(webDir, "index.html")

		r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}

			assetPath := filepath.Join(webDir, filepath.Clean("/"+r.URL.Path))
			if info, err := os.Stat(assetPath); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}

			http.ServeFile(w, r, indexFile)
		}))
	} else {
		log.Warn("web assets not found, frontend will not be served")
	}

	// Потоковый ответ ассистента может идти дольше общего таймаута,
	// поэтому этот маршрут регистрируется без middleware.Timeout.
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth(authValidator))
		r.Post("/api/v1/chats/{chat_id}/messages", chatHandler.ChatCompletion)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.Timeout(30 * time.Second))
		r.Use(auth.RequireAuth(authValidator))

		r.Route("/api/v1/quizzes", func(r chi.Router) {
			r.Post("/generate", quizHandler.GenerateQuiz)
			r.Post("/{quiz_id}/attempts", quizHandler.StartAttempt)
			r.Get("/{quiz_id}", quizHandler.GetQuiz)
		})

		r.Route("/api/v1/goals", func(r chi.Router) {
			r.Post("/", goalHandler.CreateGoal)
			r.Get("/", goalHandler.ListGoals)
			r.Get("/telegram", goalHandler.GetTelegramChatID)
			r.Put("/telegram", goalHandler.SetTelegramChatID)
			r.Post("/telegram/verification", goalHandler.RequestTelegramVerification)
			r.Get("/{goal_id}", goalHandler.GetGoal)
			r.Patch("/{goal_id}", goalHandler.UpdateGoal)
			r.Delete("/{goal_id}", goalHandler.DeleteGoal)
		})

		r.Route("/api/v1/notes", func(r chi.Router) {
			r.Post("/", notesHandler.CreateNote)
			r.Post("/from-message", notesHandler.SaveNoteFromMessage)
			r.Get("/", notesHandler.ListNotes)
			r.Get("/{note_id}", notesHandler.GetNote)
			r.Put("/{note_id}", notesHandler.UpdateNote)
			r.Delete("/{note_id}", notesHandler.DeleteNote)
		})

		r.Route("/api/v1/documents", func(r chi.Router) {
			r.Post("/", documentHandler.Upload)
			r.Get("/{id}", documentHandler.Get)
			r.Delete("/{id}", documentHandler.Delete)
		})

		r.Route("/api/v1/chats", func(r chi.Router) {
			r.Post("/", chatHandler.CreateChat)
			r.Get("/", chatHandler.GetChats)
			r.Get("/{chat_id}/messages", chatHandler.GetMessages)
			r.Get("/{chat_id}/documents", chatHandler.GetChatDocuments)
			r.Delete("/{chat_id}", chatHandler.DeleteChat)
		})

		r.Route("/api/v1/attempts", func(r chi.Router) {
			r.Get("/", quizHandler.ListUserAttempts)
			r.Get("/{attempt_id}", quizHandler.GetAttempt)
			r.Post("/{attempt_id}/answers", quizHandler.SubmitAnswer)
			r.Post("/{attempt_id}/submit", quizHandler.SubmitAttempt)
		})

		r.Route("/api/v1/profile", func(r chi.Router) {
			r.Get("/", userHandler.GetProfile)
			r.Patch("/", userHandler.UpdateProfile)
		})
	})

	srv := &http.Server{
		Addr:              httpAddr,
		Handler:           r,
		ReadHeaderTimeout: time.Second * 10,
		ReadTimeout:       time.Second * 30,
		// WriteTimeout не задаём: SSE-поток ответа ассистента может идти
		// дольше 30 секунд. Для обычных ручек лимит задаёт middleware.Timeout.
		IdleTimeout: time.Minute,
	}

	return &App{
		httpServer: srv,
		logger:     log,
		ssoConn:    ssoConn,
		agentConn:  agentConn,
		goalConn:   goalConn,
		userConn:   userConn,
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
		if err := a.agentConn.Close(); err != nil {
			a.logger.Error("close agent conn", slog.Any("error", err))
		}
		if a.goalConn != nil {
			if err := a.goalConn.Close(); err != nil {
				a.logger.Error("close goal conn", slog.Any("error", err))
			}
		}
		if a.userConn != nil {
			if err := a.userConn.Close(); err != nil {
				a.logger.Error("close user conn", slog.Any("error", err))
			}
		}

		a.logger.Info("HTTP server stopped")

	case err := <-errCh:
		return err
	}

	return nil
}
