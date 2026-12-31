package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"time"

	"github.com/go-telegram/bot"
	"github.com/joho/godotenv"
	"github.com/qury53/GC_learn/bot/internal/handler"
	"github.com/qury53/GC_learn/bot/internal/repository"
	bot_rabbitmq "github.com/qury53/GC_learn/bot/internal/transport/rabbitmq"
	"github.com/qury53/GC_learn/platform/logger"
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
	platform_rabbitmq "github.com/qury53/GC_learn/platform/rabbitmq"
	platform_telegram "github.com/qury53/GC_learn/platform/telegram"
)

var telegramCodeRe = regexp.MustCompile(`^\d{6}$`)

func newHTTPClient(config *platform_telegram.Config) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if config.APIIP != "" {
		apiIP := config.APIIP
		dialer := &net.Dialer{Timeout: config.Timeout}
		transport.DialContext = func(
			ctx context.Context,
			network string,
			address string,
		) (net.Conn, error) {
			_, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("parse telegram api address: %w", err)
			}

			return dialer.DialContext(
				ctx,
				network,
				net.JoinHostPort(apiIP, port),
			)
		}
	}

	return &http.Client{Transport: transport}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	godotenv.Load()

	loggerConfig := logger.NewConfigMust()
	logger := logger.New(loggerConfig, "telegram_bot")

	config, err := platform_telegram.NewConfig()
	if err != nil {
		logger.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	postgresConfig := pgx_pool.NewConfigMust()
	pool, err := pgx_pool.NewPool(ctx, postgresConfig)
	if err != nil {
		logger.Error("failed to initialize postgres pool", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	telegramRepo := repository.NewTelegramRepository(pool)

	var paymentPublisher handler.PaymentPublisher = handler.NoopPaymentPublisher{}

	rabbitConfig, err := platform_rabbitmq.NewConfig()
	if err != nil {
		logger.Error("failed to load rabbitmq config", slog.Any("error", err))
		os.Exit(1)
	}

	if rabbitConfig.URL == "" {
		logger.Warn(
			"rabbitmq disabled: RABBITMQ_URL is empty, goal reminders and payment events are off",
		)
	} else if conn, err := platform_rabbitmq.NewConnection(ctx, rabbitConfig); err != nil {
		logger.Warn(
			"rabbitmq disabled: failed to connect",
			slog.Any("error", err),
		)
	} else if err = bot_rabbitmq.DeclareTopology(conn); err != nil {
		_ = conn.Close()
		logger.Warn(
			"rabbitmq disabled: failed to declare topology",
			slog.Any("error", err),
		)
	} else if rawPublisher, err := platform_rabbitmq.NewPublisher(conn); err != nil {
		_ = conn.Close()
		logger.Warn(
			"rabbitmq disabled: failed to create publisher",
			slog.Any("error", err),
		)
	} else {
		paymentPublisher = bot_rabbitmq.NewPublisher(rawPublisher)

		reminderConsumer := bot_rabbitmq.NewConsumer(
			conn,
			platform_telegram.NewClient(config),
			logger,
		)

		consumerDone := make(chan struct{})
		go func() {
			defer close(consumerDone)

			if err := reminderConsumer.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				logger.Error(
					"goal reminder consumer stopped",
					slog.Any("error", err),
				)
			}
		}()

		defer func() {
			<-consumerDone
			_ = rawPublisher.Close()
			_ = conn.Close()
		}()
	}

	botHandler := handler.NewHandler(telegramRepo, paymentPublisher, logger)

	opts := []bot.Option{
		bot.WithDefaultHandler(botHandler.BaseHandler),
		bot.WithHTTPClient(time.Minute, newHTTPClient(config)),
		bot.WithCheckInitTimeout(config.Timeout),
	}

	b, err := bot.New(config.BotToken, opts...)
	if err != nil {
		logger.Error(
			"failed to create bot",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	b.RegisterHandler(
		bot.HandlerTypeMessageText,
		"/start",
		bot.MatchTypeExact,
		botHandler.MenuHandler,
	)

	b.RegisterHandler(
		bot.HandlerTypeCallbackQueryData,
		"btn_news",
		bot.MatchTypeExact,
		botHandler.NewsCallback,
	)
	b.RegisterHandlerRegexp(
		bot.HandlerTypeCallbackQueryData,
		regexp.MustCompile(`^news:(today|week|month|all)$`),
		botHandler.NewsPeriodCallback,
	)
	b.RegisterHandler(
		bot.HandlerTypeCallbackQueryData,
		"btn_verify",
		bot.MatchTypeExact, botHandler.VerifyCallback,
	)

	b.RegisterHandler(
		bot.HandlerTypeCallbackQueryData,
		"btn_subscribe",
		bot.MatchTypeExact, botHandler.SubscribeCallback,
	)

	b.RegisterHandlerRegexp(
		bot.HandlerTypeMessageText,
		telegramCodeRe,
		botHandler.VerifyCodeHandler,
	)

	b.Start(ctx)
}
