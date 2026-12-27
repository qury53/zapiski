package main

import (
	"context"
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
	"github.com/qury53/GC_learn/platform/logger"
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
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

	botHandler := handler.NewHandler(repository.NewTelegramRepository(pool), logger)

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
