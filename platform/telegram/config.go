package telegram

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config читается из переменных с префиксом TELEGRAM_.
type Config struct {
	BotToken string        `envconfig:"BOT_TOKEN" default:""`
	APIBase  string        `envconfig:"API_BASE" default:"https://api.telegram.org"`
	APIIP    string        `envconfig:"API_IP" default:""`
	Timeout  time.Duration `envconfig:"TIMEOUT" default:"10s"`
}

func NewConfig() (*Config, error) {
	var config Config
	if err := envconfig.Process("TELEGRAM", &config); err != nil {
		return nil, fmt.Errorf("failed to process telegram config: %w", err)
	}

	return &config, nil
}

