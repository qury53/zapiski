package rabbitmq

import (
	"fmt"

	platform_rabbitmq "github.com/qury53/GC_learn/platform/rabbitmq"
	"github.com/rabbitmq/amqp091-go"
	"shared/pkg/events/payment"
)

// DeclareTopology declares exchanges and queues used by the bot.
func DeclareTopology(conn *amqp091.Connection) error {
	if err := platform_rabbitmq.DeclareTopology(
		conn,
		GoalExchange,
		GoalQueue,
		RoutingGoalReminder,
	); err != nil {
		return fmt.Errorf("declare goal reminders topology: %w", err)
	}

	if err := platform_rabbitmq.DeclareTopology(
		conn,
		payment.Exchange,
		payment.Queue,
		payment.RoutingKey,
	); err != nil {
		return fmt.Errorf("declare payments topology: %w", err)
	}

	return nil
}
