package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/tracing"
	application "github.com/qury53/GC_learn/sso/internal/app"
)

const (
	serviceName = "sso"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("failed to load env", err)
	}

	loggerConfig := logger.NewConfigMust()
	log := logger.New(loggerConfig, serviceName)

	tracingConfig := tracing.NewConfig(serviceName)
	shutdownTracing, err := tracing.InitTracer(ctx, tracingConfig)
	if err != nil {
		log.Warn(
			"tracing",
			slog.String("service_name", tracingConfig.ServiceName),
			slog.Any("error", err),
		)
	} else {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdownTracing(shutdownCtx); err != nil {
				log.Warn("failed to shutdown tracing gracefully", slog.Any("error", err))
			}
		}()
	}

	appConfig := application.NewConfigMust()
	app, err := application.New(ctx, appConfig, log)

	if err != nil {
		log.Error(
			"application initializing failed",
			slog.Any("error", err),
		)

		os.Exit(1)
	}

	if err := app.Run(ctx); err != nil {
		log.Error(
			"application run error",
			slog.Any("error", err),
		)

		os.Exit(1)
	}
}
