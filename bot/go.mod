module github.com/qury53/GC_learn/bot

go 1.26.9

require (
	github.com/go-telegram/bot v1.32.0
	github.com/jackc/pgx/v5 v5.14.0
	github.com/joho/godotenv v1.5.1
	github.com/qury53/GC_learn/platform v0.0.0-00010101000000-000000000000
	github.com/rabbitmq/amqp091-go v1.17.0
	shared v0.0.0-00010101000000-000000000000
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/exaring/otelpgx v0.14.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/kelseyhightower/envconfig v1.4.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace (
	github.com/qury53/GC_learn/platform => ../platform
	shared => ../shared
)
