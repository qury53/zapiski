package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/qury53/GC_learn/api/internal/app"
	platform_logger "github.com/qury53/GC_learn/platform/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("failed to load env", err)
	}

	loggerCfg := platform_logger.NewConfigMust()
	appLog := platform_logger.New(loggerCfg, "api")
	config := app.NewConfigMust()

	connSSO, err := grpc.NewClient(config.SSO_port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("sso grpc connect", slog.Any("error", err))
	}
	defer connSSO.Close()

	connAgent, err := grpc.NewClient(config.Agent_port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("agent grpc connect", slog.Any("error", err))
	}
	defer connAgent.Close()

	connGoal, err := grpc.NewClient(config.Goal_port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("goal grpc connect", slog.Any("error", err))
	}
	defer connGoal.Close()

	connUser, err := grpc.NewClient(config.User_port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("user grpc connect", slog.Any("error", err))
	}
	defer connUser.Close()

	gateway := app.NewApp(appLog, config, connSSO, connAgent, connGoal, connUser)

	err = gateway.Run(ctx)
	if err != nil {
		log.Fatal("failed to run http-gateway server", slog.Any("error", err))
	}

}
