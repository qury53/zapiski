package tracing

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	CollectorEndpoint string
	ServiceName       string
	Environment       string
	ServiceVersion    string
	SampleRatio       float64
}

func NewConfig(serviceName string) Config {
	endpoint := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")
	if endpoint == "" {
		endpoint = "localhost:4317"
	}

	env := strings.TrimSpace(os.Getenv("ENV"))
	if env == "" {
		env = "dev"
	}

	traceRatio := 1.0
	if env == ProdEnvironment {
		traceRatio = 0.1
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("OTEL_TRACES_SAMPLER"))) {
	case "always_off":
		traceRatio = 0
	case "always_on":
		traceRatio = 1
	case "traceidratio", "parentbased_traceidratio":
		if v := strings.TrimSpace(os.Getenv("OTEL_TRACES_SAMPLER_ARG")); v != "" {
			if parsed, err := strconv.ParseFloat(v, 64); err == nil && parsed >= 0 && parsed <= 1 {
				traceRatio = parsed
			}
		}
	}

	return Config{
		CollectorEndpoint: endpoint,
		ServiceName:       serviceName,
		Environment:       env,
		ServiceVersion:    os.Getenv("SERVICE_VERSION"),
		SampleRatio:       traceRatio,
	}
}
