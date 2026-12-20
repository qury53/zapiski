package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"

	platform_rabbitmq "github.com/qury53/GC_learn/platform/rabbitmq"
)

const (
	Exchange            = "goals.events"
	Queue               = "goal.reminders"
	RoutingGoalReminder = "goal.reminder"
)

type Publisher struct {
	publisher *platform_rabbitmq.Publisher
}

func NewPublisher(publisher *platform_rabbitmq.Publisher) *Publisher {
	return &Publisher{
		publisher: publisher,
	}
}

func (p *Publisher) PublishGoalReminder(
	ctx context.Context,
	msg ReminderDue,
) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal goal reminder: %w", err)
	}

	if err := p.publisher.Publish(
		ctx,
		Exchange,
		RoutingGoalReminder,
		msg.EventID,
		body,
	); err != nil {
		return fmt.Errorf("publish goal reminder: %w", err)
	}

	return nil
}
