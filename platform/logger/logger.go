package logger

import (
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func New(config *Config, serviceName string) *Logger {
	opts := &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.Level(config.LogLevel),
	}

	stdoutHandler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(stdoutHandler)
	logger = logger.With(slog.String("service", serviceName))

	return &Logger{
		Logger: logger,
	}
}

// NewNop возвращает логгер для юнит-тестов.
func NewNop() *Logger {
	return &Logger{
		Logger: slog.New(slog.DiscardHandler),
	}
}
