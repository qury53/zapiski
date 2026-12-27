package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	goalv1 "shared/pkg/proto/goal/v1"

	grpcProm "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	goal_repository "github.com/qury53/GC_learn/goal/internal/repository/goal"
	goal_scheduler "github.com/qury53/GC_learn/goal/internal/scheduler"
	goal_service "github.com/qury53/GC_learn/goal/internal/service/goal"
	goal_transport "github.com/qury53/GC_learn/goal/internal/transport/goals"
	goal_rabbitmq "github.com/qury53/GC_learn/goal/internal/transport/rabbitmq"
	"github.com/qury53/GC_learn/platform/auth"
	clientip "github.com/qury53/GC_learn/platform/client_ip"
	"github.com/qury53/GC_learn/platform/interceptor"
	"github.com/qury53/GC_learn/platform/logger"
	prometheus_metrics "github.com/qury53/GC_learn/platform/metrics"
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
	platform_rabbitmq "github.com/qury53/GC_learn/platform/rabbitmq"
	"github.com/qury53/GC_learn/platform/ratelimit"
	"github.com/qury53/GC_learn/platform/redis"
	platform_telegram "github.com/qury53/GC_learn/platform/telegram"
	"github.com/qury53/GC_learn/platform/tracing"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type App struct {
	gRPCServer    *grpc.Server
	metricsServer *http.Server
	metricsReg    *prometheus.Registry
	log           *logger.Logger
	port          string
	closers       []func()
	background    []func(ctx context.Context) error
	shutdownTime  time.Duration
}

const (
	serviceName = "goal"
)

func New(
	ctx context.Context,
	config *Config,
	log *logger.Logger,
) (*App, error) {
	app := &App{
		log:          log,
		port:         config.GRPCPort,
		shutdownTime: config.ShutdownTimeout,
	}

	redisConfig := redis.NewConfigMust()
	postgresConfig := pgx_pool.NewConfigMust()

	redisClient, err := redis.NewClient(ctx, redisConfig)
	if err != nil {
		log.Error("failed to initialize redis client", slog.Any("error", err))
		return nil, fmt.Errorf("goal service: redis client initialization failed: %w", err)
	}
	app.closers = append(app.closers, func() { _ = redisClient.Close() })

	pool, err := pgx_pool.NewPool(ctx, postgresConfig)
	if err != nil {
		log.Error("failed to initialize postgres pool", slog.Any("error", err))
		app.Close()
		return nil, fmt.Errorf("goal service: pool initialization failed: %w", err)
	}
	app.closers = append(app.closers, pool.Close)

	rateLimiter := ratelimit.New(redisClient)

	srvMetrics := grpcProm.NewServerMetrics(
		grpcProm.WithServerHandlingTimeHistogram(),
	)

	reg := prometheus_metrics.NewRegistry()
	reg.MustRegister(srvMetrics)
	app.metricsReg = reg
	mux := http.NewServeMux()

	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("healthy"))
	})

	app.metricsServer = &http.Server{
		Addr:              net.JoinHostPort("", config.MetricsPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	authConfig := auth.NewConfigMust()
	authValidator := auth.NewValidator(authConfig.Secret, authConfig.Issuer)
	authPolicy := auth.NewPolicy()

	ratePolicies := map[string]ratelimit.Policy{
		"/goal.v1.GoalService/CreateGoal":                  {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/GetGoal":                     {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/GetGoals":                    {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/PatchGoal":                   {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/DeleteGoal":                  {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/GetTelegramChatID":           {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/SetTelegramChatID":           {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/goal.v1.GoalService/RequestTelegramVerification": {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
	}

	s := grpc.NewServer(
		tracing.GRPCServerOption(),
		grpc.ChainUnaryInterceptor(
			interceptor.RecoveryInterceptor(log),
			interceptor.TimeoutUnaryInterceptor(30*time.Second),
			clientip.UnaryServerInterceptor(),
			auth.UnaryServerInterceptor(authValidator, authPolicy),
			ratelimit.UnaryServerInterceptor(rateLimiter, ratePolicies),
			srvMetrics.UnaryServerInterceptor(),
			interceptor.LoggingUnaryInterceptor(log, serviceName),
		),
	)

	goalRepo := goal_repository.NewGoalRepository(pool)
	goalService := goal_service.NewGoalService(log, goalRepo, redisClient)
	goalTransport := goal_transport.NewGoalTransport(goalService)

	goalv1.RegisterGoalServiceServer(s, goalTransport)

	if err := app.setupReminders(ctx, config, log, goalRepo); err != nil {
		log.Error("failed to initialize reminders", slog.Any("error", err))
		app.Close()

		return nil, fmt.Errorf("goal service: reminders initialization failed: %w", err)
	}

	srvMetrics.InitializeMetrics(s)
	if config.Env == "dev" {
		reflection.Register(s)
	}

	app.gRPCServer = s

	return app, nil
}

func (a *App) setupReminders(
	ctx context.Context,
	config *Config,
	log *logger.Logger,
	goalRepo *goal_repository.GoalRepository,
) error {
	rabbitConfig, err := platform_rabbitmq.NewConfig()
	if err != nil {
		return fmt.Errorf("rabbitmq config: %w", err)
	}

	telegramConfig, err := platform_telegram.NewConfig()
	if err != nil {
		return fmt.Errorf("telegram config: %w", err)
	}

	if rabbitConfig.URL == "" || telegramConfig.BotToken == "" {
		log.Warn(
			"goal reminders disabled: RABBITMQ_URL or TELEGRAM_BOT_TOKEN is empty",
		)

		return nil
	}

	conn, err := platform_rabbitmq.NewConnection(ctx, rabbitConfig)
	if err != nil {
		log.Warn(
			"goal reminders disabled: failed to connect to rabbitmq",
			slog.Any("error", err),
		)

		return nil
	}

	if err = platform_rabbitmq.DeclareTopology(
		conn,
		goal_rabbitmq.Exchange,
		goal_rabbitmq.Queue,
		goal_rabbitmq.RoutingGoalReminder,
	); err != nil {
		_ = conn.Close()
		log.Warn(
			"goal reminders disabled: failed to declare rabbitmq topology",
			slog.Any("error", err),
		)

		return nil
	}

	publisher, err := platform_rabbitmq.NewPublisher(conn)
	if err != nil {
		_ = conn.Close()
		log.Warn(
			"goal reminders disabled: failed to create rabbitmq publisher",
			slog.Any("error", err),
		)

		return nil
	}

	a.closers = append(a.closers, func() { _ = conn.Close() })
	a.closers = append(a.closers, func() { _ = publisher.Close() })

	reminderPublisher := goal_rabbitmq.NewPublisher(publisher)
	reminderScheduler := goal_scheduler.NewReminderScheduler(
		log,
		config.ReminderInterval,
		goalRepo,
		reminderPublisher,
	)

	telegramClient := platform_telegram.NewClient(telegramConfig)
	reminderConsumer := goal_rabbitmq.NewConsumer(conn, telegramClient, log)

	a.background = append(a.background, reminderScheduler.Run, reminderConsumer.Run)

	return nil
}

func (a *App) Close() {
	for i := len(a.closers) - 1; i >= 0; i-- {
		a.closers[i]()
	}

	a.closers = nil
}

func (a *App) Run(ctx context.Context) error {
	defer a.Close()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", a.port))
	if err != nil {
		a.log.Error(
			"порт занят",
			slog.String("port", a.port),
			slog.Any("error", err),
		)

		return fmt.Errorf("listen failed: %w", err)
	}

	errChan := make(chan error, 1)

	go func() {
		a.log.Info(
			"запуск сервера метрик",
			slog.String("addr", a.metricsServer.Addr),
		)

		if err := a.metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.log.Error(
				"metrics error",
				slog.Any("error", err),
			)

			errChan <- err
		}
	}()

	go func() {
		a.log.Info(
			"запуск сервиса",
			slog.String("service", serviceName),
			slog.String("port", a.port),
		)

		if err := a.gRPCServer.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errChan <- err
		}
	}()

	for _, run := range a.background {
		go func(run func(context.Context) error) {
			if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				a.log.Error(
					"background worker stopped",
					slog.Any("error", err),
				)

				select {
				case errChan <- err:
				default:
				}
			}
		}(run)
	}

	select {
	case <-ctx.Done():
		a.log.Info(
			"остановка",
			slog.String("service", serviceName),
		)

		// ctx уже отменён (пришёл сигнал), поэтому таймаут отсчитываем от Background.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTime)
		defer cancel()

		closed := make(chan struct{})

		go func() {
			_ = a.metricsServer.Shutdown(shutdownCtx)
			a.gRPCServer.GracefulStop()
			close(closed)
		}()

		select {
		case <-closed:
			a.log.Info(
				"сервис остановлен корректно",
				slog.String("service", serviceName),
			)
		case <-shutdownCtx.Done():
			a.log.Warn("превышен shutdownTime")
			a.gRPCServer.Stop()

		}
	case err := <-errChan:
		a.log.Error("goal service error", slog.Any("error", err))
		return err

	}

	return nil
}
