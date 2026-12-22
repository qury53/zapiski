package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/qury53/GC_learn/platform/logger"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	loggerConfig := logger.NewConfigMust()
	logger := logger.New(loggerConfig, "telegram_bot")

	b, err := bot.New("", opts...)
	if err != nil {
		logger.Error(
			"failed to create bot",
			slog.Any("error", err),
		)
	}

	b.Start(ctx)
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "напишите /start для просмотра комманд",
	})
}
