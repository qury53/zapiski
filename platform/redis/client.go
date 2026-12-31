package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

type Client struct {
	*redis.Client
	timeout time.Duration
}

func (c *Client) Raw() *redis.Client { return c.Client }

func (c *Client) Timeout() time.Duration {
	return c.timeout
}

func NewClient(ctx context.Context, config *Config) (*Client, error) {
	opts := redis.Options{
		Addr:       config.Addr,
		Password:   config.Password,
		DB:         config.DB,
		MaxRetries: config.MaxRetries,
	}

	client := redis.NewClient(&opts)

	if err := redisotel.InstrumentTracing(client); err != nil {
		log.Printf("failed to trace redis")
	}

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf(
			"failed to ping redis database: %w",
			err,
		)
	}

	return &Client{
		Client:  client,
		timeout: config.CacheTTL,
	}, nil
}

func (c *Client) Close() error {
	return c.Client.Close()
}
