package rabbitmq

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config читается из переменных с префиксом RABBITMQ_.
type Config struct {
	URL     string        `envconfig:"URL" default:""`
	Timeout time.Duration `envconfig:"TIMEOUT" default:"10s"`
}

func NewConfig() (*Config, error) {
	var config Config
	if err := envconfig.Process("RABBITMQ", &config); err != nil {
		return nil, fmt.Errorf("failed to process rabbitmq config: %w", err)
	}

	return &config, nil
}

func NewConfigMust() *Config {
	config, err := NewConfig()
	if err != nil {
		panic(err)
	}

	return config
}
