# syntax=docker/dockerfile:1.7

FROM golang:1.26.9-bookworm AS go-builder

WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux

# Зеркала Go-прокси: proxy.golang.org/sum.golang.org недоступны из этой сети.
ARG GOPROXY=https://goproxy.ru,https://goproxy.io,https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
ENV GOSUMDB="sum.golang.org https://goproxy.ru/sumdb/sum.golang.org"

COPY go.work go.work.sum ./
COPY platform/go.mod platform/go.sum ./platform/
COPY shared/go.mod shared/go.sum ./shared/
COPY sso/go.mod sso/go.sum ./sso/
COPY agent/go.mod agent/go.sum ./agent/
COPY api/go.mod api/go.sum ./api/
COPY user/go.mod ./user/
COPY goal/go.mod goal/go.sum ./goal/
COPY bot/go.mod bot/go.sum ./bot/

COPY platform ./platform
COPY shared ./shared
COPY sso ./sso
COPY agent ./agent
COPY api ./api
COPY user ./user
COPY goal ./goal
COPY bot ./bot

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eu; \
    export GOTOOLCHAIN=local; \
    for svc in sso agent user goal api; do \
        go build -trimpath -ldflags="-s -w" -o "/out/$svc" "./$svc/cmd"; \
    done

FROM node:22-bookworm-slim AS web-builder

WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund --ignore-scripts

COPY web/ ./
RUN npm run build

FROM postgres:18.1-bookworm AS runtime

ENV DEBIAN_FRONTEND=noninteractive
ENV PGDATA=/app/pgdata
RUN apt-get update \
    && apt-get install -y --no-install-recommends redis-server nginx ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=go-builder /out/ /app/bin/
COPY --from=web-builder /web/dist/ /app/web/
COPY migrations/ /app/migrations/
COPY deploy/entrypoint.sh /app/entrypoint.sh
COPY deploy/nginx.conf.template /app/nginx.conf.template

RUN set -eu; \
    chmod +x /app/entrypoint.sh; \
    install -d -o postgres -g postgres /app/pgdata /var/run/postgresql /tmp/redis /tmp/api-logs; \
    gosu postgres initdb -D /app/pgdata \
        --username=postgres \
        --encoding=UTF8 \
        --locale=C \
        --auth-local=trust \
        --auth-host=trust >/dev/null; \
    printf '%s\n' \
        "listen_addresses = '127.0.0.1'" \
        "unix_socket_directories = '/var/run/postgresql'" \
        "shared_buffers = 24MB" \
        "work_mem = 4MB" \
        "maintenance_work_mem = 16MB" \
        "effective_cache_size = 64MB" \
        "max_connections = 40" \
        "fsync = off" \
        "synchronous_commit = off" \
        "full_page_writes = off" \
        "max_wal_size = 64MB" \
        "min_wal_size = 32MB" \
        "log_min_messages = warning" \
        >> /app/pgdata/postgresql.conf; \
    gosu postgres pg_ctl -D /app/pgdata -w start; \
    gosu postgres createuser -h /var/run/postgresql -p 5432 -U postgres zapiski; \
    gosu postgres createdb -h /var/run/postgresql -p 5432 -U postgres -O zapiski zapiski; \
    for migration in /app/migrations/*.up.sql; do \
        gosu postgres psql -h /var/run/postgresql -p 5432 -U zapiski -d zapiski -v ON_ERROR_STOP=1 -q -f "$migration"; \
    done; \
    gosu postgres pg_ctl -D /app/pgdata -m fast -w stop; \
    rm -f /var/run/postgresql/.s.PGSQL.* /app/pgdata/postmaster.pid

EXPOSE 8080
ENTRYPOINT ["/app/entrypoint.sh"]
