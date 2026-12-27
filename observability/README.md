# Observability

Стек наблюдаемости для локальной разработки: метрики, логи и трассировки.

```
                      ┌──────────────────────────────┐
 Go-сервисы (OTLP) ──▶│ otel-collector :4317/:4318   │──▶ tempo :3200 ──▶ Grafana :3000
 api / sso / agent    │  batch + memory_limiter      │──▶ prometheus :9090 (span metrics, exemplars)
 user / goal          │  spanmetrics connector       │
                      └──────────────────────────────┘
 Логи контейнеров ───▶ alloy ──▶ loki :3100 ─────────────────────────────▶ Grafana :3000
 Метрики /metrics  ───────────────────────────────▶ prometheus :9090 ────▶ Grafana :3000
```

## Сервисы и порты

| Сервис | Контейнер | Порт на хосте | Назначение |
| --- | --- | --- | --- |
| OTel Collector (contrib) | `zapiski-otel-collector` | `4317` (gRPC), `4318` (HTTP), `8888` (self-metrics) | Единая точка приёма OTLP-трейсов |
| Grafana Tempo | `zapiski-tempo` | `3200` | Хранилище и UI трейсов |
| Prometheus | `zapiski-prometheus` | `9090` | Метрики, в т.ч. RED-метрики из спанов |
| Grafana | `zapiski-grafana` | `3000` | UI, datasources Tempo/Loki/Prometheus |
| Loki | `zapiski-loki` | `3100` | Логи |
| Alloy | `zapiski-alloy` | `12345` | Сбор логов Docker-контейнеров |

Что настроено в этом каталоге:

- `otel-collector/config.yml` — OTLP receiver, `batch`, `memory_limiter`, экспорт в Tempo и Prometheus Remote Write; коннектор `spanmetrics` считает RED-метрики из спанов и добавляет exemplars (ссылки из метрики в трейс).
- `tempo/tempo.yml` — монолитный Tempo с локальным хранилищем (retention 24h).
- `grafana/provisioning/datasources/datasources.yaml` — datasources с фиксированными UID (`prometheus`, `loki`, `tempo`), связки: Tempo → Loki, Tempo → Prometheus (RED-графики), Loki `trace_id` → Tempo, Prometheus exemplar → Tempo.
- `prometheus/prometheus.yml` — скрейп self-metrics коллектора и Tempo.
- `docker-compose.obs.yml` — сервисы стека в сети `zapiski-net`.
- Корневой `docker-compose.yml` — для `zapiski-sso`, `zapiski-agent`, `zapiski-user`, `zapiski-goal`, `zapiski-api` уже прокинуты `OTEL_SERVICE_NAME` и `OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4317`.

Запуск стека:

```bash
task docker-obs-up   # Grafana: http://localhost:3000, логин/пароль из .env (GF_SECURITY_ADMIN_*)
```

**Трейсинг уже включён** в `api`, `sso`, `user`, `goal`, `agent` (инициализация в `cmd/main.go`, gRPC через `platform/tracing`, HTTP gateway через `otelchi`). Ниже — как это устроено и что подключать дальше.

---

## Как трейсинг интегрирован в сервисы

Цель: один распределённый трейс на HTTP-запрос `api` → gRPC `sso`/`agent`/`goal`/`user` → Postgres/Redis/LLM, с `trace_id` в логах.

Endpoint и сэмплирование передаются стандартными переменными окружения (добавлены в `.env.example`):

```env
# Для запуска сервисов на хосте (task run)
ENV=dev
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
OTEL_EXPORTER_OTLP_PROTOCOL=grpc
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=1.0
```

В Docker Compose для сервисов уже выставлен `OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4317` (сеть `zapiski-net` общая со стеком observability). `OTEL_SERVICE_NAME` в compose дублирует имя, которое код передаёт в `tracing.NewConfig(...)`.

### 1. Общий пакет инициализации — `platform/tracing`

Добавьте зависимости в модуль `platform` (он общий для всех сервисов):

```bash
cd platform
go get go.opentelemetry.io/otel \
  go.opentelemetry.io/otel/sdk \
  go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc \
  go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc \
  go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp
```

Пример `platform/tracing/tracing.go` (это ориентир, а не готовый файл):

```go
package tracing

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

// New читает OTEL_EXPORTER_OTLP_ENDPOINT/PROTOCOL из окружения.
// Возвращает shutdown — обязательно вызывать при остановке сервиса.
func New(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	exp, err := otlptracegrpc.New(ctx) // endpoint берётся из OTEL_EXPORTER_OTLP_ENDPOINT
	if err != nil {
		return nil, fmt.Errorf("create otlp trace exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create otel resource: %w", err)
	}

	ratio := 1.0
	if v, err := strconv.ParseFloat(os.Getenv("OTEL_TRACES_SAMPLER_ARG"), 64); err == nil {
		ratio = v
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		// ParentBased обязателен: дочерние сервисы должны уважать решение родителя.
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp.Shutdown, nil
}
```

Если версия OTel SDK не понимает схему `http://` в `OTEL_EXPORTER_OTLP_ENDPOINT`, используйте явные опции: `otlptracegrpc.WithEndpoint("otel-collector:4317"), otlptracegrpc.WithInsecure()` (или `localhost:4317` для хоста).

Инициализация в `cmd/main.go` каждого сервиса (`api`, `sso`, `agent`, `user`, `goal`) — рядом с созданием логгера:

```go
tracingConfig := tracing.NewConfig("agent")
shutdown, err := tracing.InitTracer(ctx, tracingConfig)
if err != nil {
	log.Warn("tracing", slog.String("service_name", tracingConfig.ServiceName), slog.Any("error", err))
} else {
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdown(shutdownCtx)
	}()
}
```

Важно: трейсинг должен быть необязательным. Если коллектор недоступен, сервис должен запускаться и работать (экспортер OTLP шлёт батчи асинхронно и просто пишет ошибки в лог) — не роняйте старт из-за недоступного observability-стека.

### 2. gRPC-серверы

Во всех сервисах (`api`, `sso`, `agent`, `user`, `goal`) gRPC-сервер создаётся с опцией `tracing.GRPCServerOption()` — это `grpc.StatsHandler(otelgrpc.NewServerHandler())`, покрывающий unary и stream RPC, включая propagation `traceparent`:

```go
grpcServer := grpc.NewServer(
	tracing.GRPCServerOption(),
	grpc.ChainUnaryInterceptor(
		// ... существующие интерсепторы без изменений
	),
)
```

### 3. gRPC-клиенты в API gateway

В `api/cmd/main.go` каждый `grpc.NewClient(...)` получает `tracing.GRPCClientOption()`:

```go
connSSO, err := grpc.NewClient(config.SSO_port,
	grpc.WithTransportCredentials(insecure.NewCredentials()),
	tracing.GRPCClientOption(),
)
```

После этого `ctx`, который приходит из HTTP-хендлеров, автоматически несёт traceparent, и спаны `api → sso/agent/goal/user` склеиваются в один трейс. Ничего в адаптерах менять не нужно — они уже прокидывают `ctx`.

### 4. HTTP gateway

В `api/internal/app/app.go` chi-роутер обёрнут middleware `otelchi.Middleware("api", otelchi.WithChiRoutes(r), otelchi.WithFilter(...))`: спаны получают шаблонные имена маршрутов, а health/metrics/статика отфильтрованы через `/api/`.

Ошибки в ручных бизнес-спанах записываются через `tracing.EndSpan(span, err)`:

```go
ctx, span := tracing.StartSpan(ctx, "sso.login")
defer func() { tracing.EndSpan(span, err) }()
```

### 5. `trace_id` в логах

Сейчас `platform/logger` пишет `slog` в JSON, а интерсепторы (`platform/interceptor/logging.go`) вызывают `log.Info(...)` без контекста. Два шага:

1. Оберните JSON-handler в `platform/logger`, чтобы он добавлял `trace_id` и `span_id` из `ctx`:

```go
type traceHandler struct{ next slog.Handler }

func (h traceHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r = r.Clone(ctx)
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.next.Handle(ctx, r)
}

func (h traceHandler) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }
func (h traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler      { return traceHandler{next: h.next.WithAttrs(attrs)} }
func (h traceHandler) WithGroup(name string) slog.Handler            { return traceHandler{next: h.next.WithGroup(name)} }
```

Так как `logger.Logger` встраивает `*slog.Logger`, у него уже есть `InfoContext(ctx, ...)` / `ErrorContext(ctx, ...)`.

2. В `platform/interceptor/logging.go` замените `log.Info(...)` на `log.InfoContext(ctx, ...)`, а для стримов — на `log.InfoContext(ss.Context(), ...)`. Для `RecoveryInterceptor` контекст тоже есть — используйте `ErrorContext`.

Формат `"trace_id":"<hex>"` уже подхватывается provisioning-ом Grafana: В Tempo появится ссылка `View trace in Tempo`. Также `tracesToLogsV2` в Tempo ищет логи по `trace_id` и имени контейнера.

### 6. Postgres, Redis, LLM-клиент, RabbitMQ

- **Postgres** (`platform/postgres/pool.go`): после `pgxConf, err := pgxpool.ParseConfig(connString)` добавьте
  `pgxConf.ConnConfig.Tracer = otelpgx.NewTracer()` (`github.com/exaring/otelpgx`). Все запросы через `pool` автоматически станут спанами с SQL-атрибутами.
- **Redis** (`platform/redis/client.go`): после `client := redis.NewClient(&opts)` добавьте
  `client.AddHook(redisotel.NewTracingHook())` (`github.com/redis/go-redis/extra/redisotel/v9`, он в комплекте go-redis v9).
- **LLM/HTTP-вызовы** (`agent/internal/core/pkg/ai_provider/smartapi`): заверните транспорт `http.Client`:
  `httpClient := &http.Client{Timeout: ..., Transport: otelhttp.NewTransport(http.DefaultTransport)}`. Внешние вызовы LLM получат отдельные спаны, а в Grafana будет видно, сколько времени ушло на модель.
- **RabbitMQ** (`goal/internal/transport/rabbitmq/publisher.go`, `consumer.go`): контекст через очередь сам не течёт. При публикации положите заголовки в `amqp091.Publishing.Headers` через
  `propagation.HeaderCarrier{}` → `propagation.TraceContext{}.Inject(ctx, carrier)`, а у консьюмера извлеките их (`Extract`) и создайте `ctx = otel.GetTextMapPropagator().Extract(context.Background(), carrier)` для обработки сообщения. Так трейс целей и напоминаний не оборвётся на брокере.
- **Telegram** (`platform/telegram/client.go`): можно тоже обернуть HTTP-транспорт в `otelhttp.NewTransport`, но это не обязательный шаг.

### 7. Сэмплирование

- Dev/локально: `OTEL_TRACES_SAMPLER_ARG=1.0` (100% трейсов, удобно отлаживать).
- Prod: `0.05`–`0.1` (5–10%) на входном `api`, а внутри — `ParentBased`, чтобы либо весь распределённый трейс был записан, либо ни одного. Сэмплирование по `TraceIDRatioBased` детерминированное, так что разные сервисы при одинаковой доле сэмплирования примут одинаковое решение.
- Если понадобится «все ошибки обязательно в трейсах» — добавьте в `otel-collector/config.yml` процессор `tail_sampling` перед экспортом в Tempo (сейчас его нет намеренно: сначала базовый стек).

### 8. Проверка

1. `task docker-obs-up` и `task run` (или `docker compose up -d --build`).
2. Grafana → Explore → Tempo → Search: выберите сервис `agent` / `api`, должен появиться трейс.
3. Grafana → Explore → Prometheus → запрос `traces_span_metrics_calls_total` — должны быть RED-метрики из спанов; у графика сойдутся exemplars (ромбики) на трейсы.
4. В логе любого сервиса найдите `"trace_id":"..."` — в Loki это поле станет ссылкой на трейс в Tempo.
5. В Tempo внутри трейса должны быть связи: от HTTP-спана `api` к gRPC-спанам downstream-сервисов, от gRPC-спанов к запросам в Postgres/Redis/HTTP LLM.

## Полезные мелочи

- **Не менять порты существующих метрик** (`SSO_METRICS_PORT=9091` и т.д.) — Prometheus уже скрейпит их.
- **Метки span metrics**: в `otel-collector` включён `target_info` у `prometheusremotewrite`, поэтому resource-атрибуты (включая `service_name`) попадают в метки `traces_span_metrics_calls_total` и используются в связке Tempo → Prometheus.
- **Кардинальность**: имена спанов должны быть шаблонными (`GET /api/v1/notes/{note_id}`), а не содержать id/URL. Не добавляйте user_id/email в атрибуты спанов — это персональные данные и лишние метки в span metrics.
- **Tempo не хранит трейсы вечно**: `block_retention: 24h` в `observability/tempo/tempo.yml`, поменяйте при необходимости.
- Если правите provisioning datasources — Grafana перечитывает provisioning только при старте: `docker compose -f observability/docker-compose.obs.yml restart grafana`.
