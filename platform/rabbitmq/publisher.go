package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	mu      sync.Mutex
	ch      *amqp091.Channel
	returns <-chan amqp091.Return
}

func NewPublisher(conn *amqp091.Connection) (*Publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf(
			"publisher connection error: %w",
			err,
		)
	}

	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		return nil, fmt.Errorf("publisher enable confirms: %w", err)
	}

	return &Publisher{
		mu:      sync.Mutex{},
		ch:      ch,
		returns: ch.NotifyReturn(make(chan amqp091.Return, 1)),
	}, nil
}

func (p *Publisher) Publish(
	ctx context.Context,
	exchange string,
	routingKey string,
	messageID string,
	body []byte,
) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	conf, err := p.ch.PublishWithDeferredConfirmWithContext(
		ctx,
		exchange,
		routingKey,
		true,  // mandatory
		false, // immediate
		amqp091.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp091.Persistent,
			MessageId:    messageID,
			Timestamp:    time.Now(),
			Body:         body,
		},
	)
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	acked, err := conf.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("wait confirm: %w", err)
	}
	if !acked {
		return errors.New("message nacked by broker")
	}

	select {
	case r := <-p.returns:
		return fmt.Errorf("message returned: %d %s", r.ReplyCode, r.ReplyText)
	default:
	}

	return nil
}

func (p *Publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.ch.Close()
}
