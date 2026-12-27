package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// NewConnection открывает соединение с RabbitMQ.
// Пустой URL считается отключённой интеграцией — вызывающая сторона сама решает,
// запускать ли фоновые обработчики.
func NewConnection(ctx context.Context, config *Config) (*amqp091.Connection, error) {
	if config == nil || config.URL == "" {
		return nil, errors.New("rabbitmq url is empty")
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	timeout := config.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	conn, err := amqp091.DialConfig(config.URL, amqp091.Config{
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
		Dial: func(network, addr string) (net.Conn, error) {
			return net.DialTimeout(network, addr, timeout)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("connect to rabbitmq: %w", err)
	}

	return conn, nil
}

// DeclareTopology создаёт durable exchange/queue и связывает их.
// Повторный вызов безопасен.
func DeclareTopology(
	conn *amqp091.Connection,
	exchange string,
	queue string,
	routingKey string,
) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err := ch.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare exchange %q: %w", exchange, err)
	}

	if _, err := ch.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare queue %q: %w", queue, err)
	}

	if err := ch.QueueBind(queue, routingKey, exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %q: %w", queue, err)
	}

	return nil
}

func DeclareTopologyWithDLQ(
	conn *amqp091.Connection,
	exchange string,
	queue string,
	routingKey string,
) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	dlx := exchange + ".dlx"
	dlq := queue + ".dlq"

	//сначала объявляем dlq и dlx
	if err := ch.ExchangeDeclare(
		dlx,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare dlx %q: %w", dlx, err)
	}

	if _, err := ch.QueueDeclare(
		dlq,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare dlq %q: %w", dlq, err)
	}

	if err := ch.QueueBind(dlq, "", dlx, false, nil); err != nil {
		return fmt.Errorf("bind dlq %q to %q: %w", dlq, dlx, err)
	}

	//а потом дефолтные exchange и queue
	if err := ch.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare exchange %q: %w", exchange, err)
	}

	if _, err := ch.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		amqp091.Table{
			"x-dead-letter-exchange": dlx,
		},
	); err != nil {
		return fmt.Errorf("declare queue %q: %w", queue, err)
	}

	if err := ch.QueueBind(queue, routingKey, exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %q: %w", queue, err)
	}

	return nil
}
