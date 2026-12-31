package rabbitmq

import (
	"fmt"
	"shared/pkg/events/payment"

	platform_rabbitmq "github.com/qury53/GC_learn/platform/rabbitmq"
	"github.com/rabbitmq/amqp091-go"
)

// DeclareTopology объявляет exchange и очередь для событий оплаты.
// Повторный вызов безопасен.
func DeclareTopology(conn *amqp091.Connection) error {
	if err := platform_rabbitmq.DeclareTopologyWithDLQ(
		conn,
		payment.Exchange,
		payment.UserQueue,
		payment.RoutingKey,
	); err != nil {
		return fmt.Errorf("declare user payments topology: %w", err)
	}

	return nil
}
