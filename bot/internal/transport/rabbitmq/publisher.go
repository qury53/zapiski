package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"shared/pkg/events/payment"

	platform_rabbitmq "github.com/qury53/GC_learn/platform/rabbitmq"
)

type Publisher struct {
	publisher *platform_rabbitmq.Publisher
}

func NewPublisher(publisher *platform_rabbitmq.Publisher) *Publisher {
	return &Publisher{
		publisher: publisher,
	}
}

func (p *Publisher) PublishPayment(
	ctx context.Context,
	msg payment.PaymentSucceeded,
) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal payment subscription: %w", err)
	}

	if err := p.publisher.Publish(
		ctx,
		payment.Exchange,
		payment.RoutingKey,
		msg.EventID,
		body,
	); err != nil {
		return fmt.Errorf("publish payment subscription: %w", err)
	}

	return nil
}
