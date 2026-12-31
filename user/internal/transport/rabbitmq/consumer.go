package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	shared_errors "github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/user/internal/core/errors"
	"github.com/rabbitmq/amqp091-go"
	"shared/pkg/events/payment"
)

const handleTimeout = 15 * time.Second

type SubscriptionService interface {
	SetSubscription(
		ctx context.Context,
		userID int64,
		days int64,
	) (domain.UserProfile, error)
}

type Consumer struct {
	conn    *amqp091.Connection
	service SubscriptionService
	log     *logger.Logger
}

func NewConsumer(
	conn *amqp091.Connection,
	service SubscriptionService,
	log *logger.Logger,
) *Consumer {
	return &Consumer{
		conn:    conn,
		service: service,
		log:     log,
	}
}

// Run читает события успешной оплаты и продлевает подписку пользователю.
// Возвращает ошибку, если соединение с RabbitMQ неожиданно закрылось.
func (c *Consumer) Run(ctx context.Context) error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("open payment consumer channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err = ch.Qos(10, 0, false); err != nil {
		return fmt.Errorf("set payment consumer qos: %w", err)
	}

	deliveries, err := ch.Consume(
		payment.UserQueue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume payment events: %w", err)
	}

	c.log.Info("payment consumer started", slog.String("queue", payment.UserQueue))

	for {
		select {
		case <-ctx.Done():
			return nil

		case delivery, ok := <-deliveries:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}

				return fmt.Errorf("payment deliveries channel closed")
			}

			c.handle(ctx, delivery)
		}
	}
}

func (c *Consumer) handle(
	ctx context.Context,
	delivery amqp091.Delivery,
) {
	var event payment.PaymentSucceeded
	if err := json.Unmarshal(delivery.Body, &event); err != nil {
		c.log.Error(
			"invalid payment event payload",
			slog.String("message_id", delivery.MessageId),
			slog.Any("error", err),
		)

		_ = delivery.Nack(false, false)

		return
	}

	if event.EventType != payment.RoutingKey ||
		event.UserID <= 0 ||
		event.SubscriptionDays <= 0 {
		c.log.Warn(
			"skip invalid payment event",
			slog.String("event_id", event.EventID),
			slog.String("event_type", event.EventType),
			slog.Int64("user_id", event.UserID),
			slog.Int("subscription_days", event.SubscriptionDays),
		)

		_ = delivery.Nack(false, false)

		return
	}

	handleCtx, cancel := context.WithTimeout(ctx, handleTimeout)
	_, err := c.service.SetSubscription(
		handleCtx,
		event.UserID,
		int64(event.SubscriptionDays),
	)
	cancel()

	if err != nil {
		permanent := errors.Is(err, core_errors.ErrNotFound) ||
			errors.Is(err, shared_errors.ErrInvalidArgument)
		requeue := !permanent && !delivery.Redelivered

		c.log.Error(
			"failed to apply payment subscription",
			slog.String("event_id", event.EventID),
			slog.String("charge_id", event.TelegramPaymentChargeID),
			slog.Int64("user_id", event.UserID),
			slog.Bool("requeue", requeue),
			slog.Any("error", err),
		)

		_ = delivery.Nack(false, requeue)

		return
	}

	c.log.Info(
		"subscription extended by payment event",
		slog.String("event_id", event.EventID),
		slog.String("charge_id", event.TelegramPaymentChargeID),
		slog.Int64("user_id", event.UserID),
		slog.Int("days", event.SubscriptionDays),
	)

	if err := delivery.Ack(false); err != nil {
		c.log.Error(
			"failed to ack payment event",
			slog.String("event_id", event.EventID),
			slog.Any("error", err),
		)
	}
}
