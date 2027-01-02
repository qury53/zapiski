package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	v1 "shared/pkg/proto/agent/v1"
	"time"

	grpcProm "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
	ai_provider_smartapi "github.com/qury53/GC_learn/agent/internal/core/pkg/ai_provider/smartapi"
	chat_postgres_repository "github.com/qury53/GC_learn/agent/internal/repository/chat"
	document_repository "github.com/qury53/GC_learn/agent/internal/repository/document"
	message_postgres_repository "github.com/qury53/GC_learn/agent/internal/repository/message"
	notes_repository "github.com/qury53/GC_learn/agent/internal/repository/notes"
	quiz_repository "github.com/qury53/GC_learn/agent/internal/repository/quiz"
	agent_service "github.com/qury53/GC_learn/agent/internal/service/agent"
	document_service "github.com/qury53/GC_learn/agent/internal/service/document"
	notes_service "github.com/qury53/GC_learn/agent/internal/service/notes"
	quiz_service "github.com/qury53/GC_learn/agent/internal/service/quiz"
	agent_transport "github.com/qury53/GC_learn/agent/internal/transport/agent"
	document_transport "github.com/qury53/GC_learn/agent/internal/transport/document"
	notes_transport "github.com/qury53/GC_learn/agent/internal/transport/notes"
	quiz_transport "github.com/qury53/GC_learn/agent/internal/transport/quiz"
	"github.com/qury53/GC_learn/platform/auth"
	clientip "github.com/qury53/GC_learn/platform/client_ip"
	"github.com/qury53/GC_learn/platform/interceptor"
	"github.com/qury53/GC_learn/platform/logger"
	prometheus_metrics "github.com/qury53/GC_learn/platform/metrics"
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
	"github.com/qury53/GC_learn/platform/ratelimit"
	"github.com/qury53/GC_learn/platform/redis"
	"github.com/qury53/GC_learn/platform/tracing"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	serviceName = "agent"
)

type App struct {
	grpcServer   *grpc.Server
	log          *logger.Logger
	metricsReg   *prometheus.Registry
	metricsSrv   *http.Server
	port         string
	closers      []func()
	shutdownTime time.Duration
}

func New(
	ctx context.Context,
	log *logger.Logger,
	config *Config,
) (*App, error) {
	app := &App{
		log:          log,
		port:         config.GRPC_port,
		shutdownTime: config.ShutdownTime,
	}

	providerConfig := ai_provider_smartapi.NewConfigMust()
	// deprecated gc provider
	// provider := ai_provider_gc.NewGCProvider(config)
	provider := ai_provider_smartapi.NewSmartAPIProvider(providerConfig, log)

	postgresConfig := pgx_pool.NewConfigMust()
	pool, err := pgx_pool.NewPool(ctx, postgresConfig)
	if err != nil {
		log.Error("failed to initialize postgres pool", slog.Any("error", err))
		app.Close()

		return nil, fmt.Errorf("postgres pool initialization failed: %w", err)
	}
	redisConfig := redis.NewConfigMust()
	redisClient, err := redis.NewClient(ctx, redisConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis client")
	}

	rateLimiter := ratelimit.New(redisClient)

	app.closers = append(app.closers, pool.Close)

	chatRepository := chat_postgres_repository.NewChatRepository(pool)
	messageRepository := message_postgres_repository.NewMessageRepository(pool)
	documentRepository := document_repository.NewDocumentRepository(pool)

	metrics := agent_metrics.NewMetrics()

	service := agent_service.NewAgentService(log, provider, chatRepository, messageRepository, documentRepository, metrics)
	transport := agent_transport.NewAgentTransport(service, log)

	noteRepository := notes_repository.NewNoteRepository(pool)
	noteService := notes_service.NewNoteService(log, noteRepository, chatRepository, messageRepository, metrics)
	noteTransport := notes_transport.NewNoteTransport(noteService, log)

	documentService := document_service.NewDocumentService(documentRepository, metrics)
	documentTransport := document_transport.NewDocumentTransport(documentService)

	quizRepository := quiz_repository.NewQuizRepository(pool)
	quizService := quiz_service.NewQuizService(log, quizRepository, provider, noteService, documentRepository, metrics)
	quizTransport := quiz_transport.NewQuizTransport(quizService, log)

	srvMetrics := grpcProm.NewServerMetrics(
		grpcProm.WithServerHandlingTimeHistogram(),
	)

	reg := prometheus_metrics.NewRegistry(
		prometheus_metrics.WithCollectors(metrics.Collectors()...),
	)
	reg.MustRegister(srvMetrics)

	app.metricsReg = reg

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("healthy"))
	})

	app.metricsSrv = &http.Server{
		Addr:              net.JoinHostPort("", config.MetricsPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	authConfig := auth.NewConfigMust()
	authValidator := auth.NewValidator(authConfig.Secret, authConfig.Issuer)
	authPolicy := auth.NewPolicy()

	ratePolicies := map[string]ratelimit.Policy{
		"/agent.v1.AgentService/ChatCompletion":     {Limit: ratelimit.AIRequest, Key: ratelimit.UserIDKey},
		"/agent.v1.AgentService/CreateChat":         {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.AgentService/GetChats":           {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.AgentService/GetMessages":        {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.AgentService/GetChatDocuments":   {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.AgentService/DeleteChat":         {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.NoteService/CreateNote":          {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.NoteService/GetNote":             {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.NoteService/SaveNoteFromMessage": {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.NoteService/ListNotes":           {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.NoteService/UpdateNote":          {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.NoteService/DeleteNote":          {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/GenerateQuiz":        {Limit: ratelimit.AIRequest, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/GetQuiz":             {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/StartAttempt":        {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/SubmitAnswer":        {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/SubmitAttempt":       {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/GetAttempt":          {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.QuizService/ListUserAttempts":    {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.DocumentService/GetDocument":     {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
		"/agent.v1.DocumentService/DeleteDocument":  {Limit: ratelimit.APIUser, Key: ratelimit.UserIDKey},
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
		grpc.ChainStreamInterceptor(
			interceptor.RecoveryStreamInterceptor(log),
			interceptor.TimeoutStreamInterceptor(3*time.Minute),
			clientip.StreamServerInterceptor(),
			auth.StreamServerInterceptor(authValidator, authPolicy),
			ratelimit.StreamServerInterceptor(rateLimiter, ratePolicies),
			srvMetrics.StreamServerInterceptor(),
			interceptor.LoggingStreamInterceptore(log, serviceName),
		),
	)

	v1.RegisterAgentServiceServer(s, transport)
	v1.RegisterNoteServiceServer(s, noteTransport)
	v1.RegisterDocumentServiceServer(s, documentTransport)
	v1.RegisterQuizServiceServer(s, quizTransport)
	srvMetrics.InitializeMetrics(s)
	if config.Env == "dev" {
		reflection.Register(s)
	}

	app.grpcServer = s

	return app, nil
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
			"запуск http сервера метрик",
			slog.String("addr", a.metricsSrv.Addr),
		)

		if err := a.metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.log.Error(
				"metrics error",
				slog.Any("error", err),
			)

			errChan <- err
		}
	}()

	go func() {
		a.log.Info("agent запущен", slog.String("port", a.port))
		if err := a.grpcServer.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errChan <- err
		}
	}()

	select {
	case <-ctx.Done():
		a.log.Info("остановка agent")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTime)
		defer cancel()

		closed := make(chan struct{})

		go func() {
			_ = a.metricsSrv.Shutdown(shutdownCtx)
			a.grpcServer.GracefulStop()
			close(closed)
		}()

		select {
		case <-closed:
			a.log.Info("agent сервис остановлен корректно")
		case <-shutdownCtx.Done():
			a.log.Warn("превышен shutdownTime")
			a.grpcServer.Stop()
		}

	case err := <-errChan:
		a.log.Error("agent service error", slog.Any("error", err))
		return err
	}

	return nil
}
