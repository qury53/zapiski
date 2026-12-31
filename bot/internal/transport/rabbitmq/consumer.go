package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/rabbitmq/amqp091-go"
)

const sendTimeout = 15 * time.Second

type TelegramSender interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
}

type Consumer struct {
	conn     *amqp091.Connection
	telegram TelegramSender
	log      *logger.Logger
}

func NewConsumer(
	conn *amqp091.Connection,
	telegram TelegramSender,
	log *logger.Logger,
) *Consumer {
	return &Consumer{
		conn:     conn,
		telegram: telegram,
		log:      log,
	}
}

// Run читает события напоминаний и отправляет их в Telegram.
// Возвращает ошибку, если соединение с RabbitMQ неожиданно закрылось.
func (c *Consumer) Run(ctx context.Context) error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("open consumer channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err = ch.Qos(10, 0, false); err != nil {
		return fmt.Errorf("set consumer qos: %w", err)
	}

	queue, err := ch.QueueDeclare(
		GoalQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare consumer queue: %w", err)
	}

	deliveries, err := ch.Consume(
		queue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume goal reminders: %w", err)
	}

	c.log.Info("goal reminder consumer started", slog.String("queue", queue.Name))

	for {
		select {
		case <-ctx.Done():
			return nil

		case delivery, ok := <-deliveries:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}

				return fmt.Errorf("goal reminder deliveries channel closed")
			}

			c.handle(ctx, delivery)
		}
	}
}

func (c *Consumer) handle(
	ctx context.Context,
	delivery amqp091.Delivery,
) {
	var event ReminderDue
	if err := json.Unmarshal(delivery.Body, &event); err != nil {
		c.log.Error(
			"invalid goal reminder payload",
			slog.String("message_id", delivery.MessageId),
			slog.Any("error", err),
		)

		_ = delivery.Nack(false, false)

		return
	}

	if event.TelegramChatID <= 0 || strings.TrimSpace(event.Title) == "" {
		c.log.Warn(
			"skip goal reminder without telegram chat or title",
			slog.Int64("goal_id", event.GoalID),
			slog.Int64("user_id", event.UserID),
		)

		_ = delivery.Ack(false)

		return
	}

	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	err := c.telegram.SendMessage(
		sendCtx,
		event.TelegramChatID,
		"Напоминание: "+event.Title,
	)
	cancel()

	if err != nil {
		// Один быстрый ретрай, дальше сообщение отбрасываем,
		// чтобы не зациклить очередь навсегда.
		requeue := !delivery.Redelivered

		c.log.Error(
			"failed to send goal reminder",
			slog.Int64("goal_id", event.GoalID),
			slog.Int64("user_id", event.UserID),
			slog.Bool("requeue", requeue),
			slog.Any("error", err),
		)

		_ = delivery.Nack(false, requeue)

		return
	}

	if err := delivery.Ack(false); err != nil {
		c.log.Error(
			"failed to ack goal reminder",
			slog.Int64("goal_id", event.GoalID),
			slog.Any("error", err),
		)
	}
}
