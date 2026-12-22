package app

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Host       string `envconfig:"GATEWAY_HOST" required:"true"`
	HTTP_port  string `envconfig:"GATEWAY_API_HTTP_ADDR" required:"true"`
	SSO_port   string `envconfig:"GATEWAY_SSO_GRPC_ADDR" required:"true"`
	Agent_port string `envconfig:"AGENT_GRPC_ADDR" required:"true"`
	Goal_port  string `envconfig:"GOAL_GRPC_ADDR" required:"true"`
	User_port  string `envconfig:"GATEWAY_USER_GRPC_ADDR" required:"true"`
}

func NewConfig() (*Config, error) {
	var config Config
	if err := envconfig.Process("GATEWAY", &config); err != nil {
		return nil, fmt.Errorf("failed process gateway config: %w", err)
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
