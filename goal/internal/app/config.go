package app

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	GRPCPort         string        `envconfig:"GRPC_PORT" default:"1111"`
	ShutdownTimeout  time.Duration `envconfig:"SHUTDOWN_TIME" default:"30s"`
	MetricsPort      string        `envconfig:"METRICS_PORT" default:"9094"`
	Env              string        `envconfig:"ENV" default:"dev"`
	ReminderInterval time.Duration `envconfig:"REMINDER_INTERVAL" default:"1m"`
}

func NewConfig() (*Config, error) {
	var config Config
	if err := envconfig.Process("GOAL", &config); err != nil {
		return nil, fmt.Errorf("failed to process goal config: %w", err)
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
