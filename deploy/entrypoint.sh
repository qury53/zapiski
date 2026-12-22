#!/bin/bash
set -Eeuo pipefail

log() {
    printf '[entrypoint] %s\n' "$*" >&2
}

export PORT="${PORT:-8080}"
export PGDATA="/app/pgdata"
export POSTGRES_HOST="${POSTGRES_HOST:-127.0.0.1}"
export POSTGRES_PORT="${POSTGRES_PORT:-5432}"
export POSTGRES_DB="${POSTGRES_DB:-zapiski}"
export POSTGRES_USER="${POSTGRES_USER:-zapiski}"
export GATEWAY_HOST="${GATEWAY_HOST:-0.0.0.0}"
export GATEWAY_API_HTTP_ADDR="${GATEWAY_API_HTTP_ADDR:-127.0.0.1:18080}"
export GATEWAY_SSO_GRPC_ADDR="${GATEWAY_SSO_GRPC_ADDR:-127.0.0.1:50051}"
export GATEWAY_AGENT_GRPC_ADDR="${GATEWAY_AGENT_GRPC_ADDR:-127.0.0.1:5678}"
export GATEWAY_GOAL_GRPC_ADDR="${GATEWAY_GOAL_GRPC_ADDR:-127.0.0.1:50054}"
export GATEWAY_USER_GRPC_ADDR="${GATEWAY_USER_GRPC_ADDR:-127.0.0.1:50053}"
export SSO_GRPC_PORT="${SSO_GRPC_PORT:-50051}"
export USER_GRPC_PORT="${USER_GRPC_PORT:-50053}"
export AGENT_GRPC_PORT="${AGENT_GRPC_PORT:-5678}"
export GOAL_GRPC_PORT="${GOAL_GRPC_PORT:-50054}"
export GOAL_METRICS_PORT="${GOAL_METRICS_PORT:-9095}"
export REDIS_ADDR="${REDIS_ADDR:-127.0.0.1:6379}"
export LOGGER_FOLDER="${LOGGER_FOLDER:-/tmp/api-logs}"

: "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}"
: "${REDIS_PASSWORD:?REDIS_PASSWORD is required}"
: "${AUTH_JWT_SECRET:?AUTH_JWT_SECRET is required}"
: "${ENCRYPTION_SECRET:?ENCRYPTION_SECRET is required}"
: "${SMTP_SENDER_EMAIL:?SMTP_SENDER_EMAIL is required}"
: "${SMTP_ADDR:?SMTP_ADDR is required}"
: "${SMTP_HOST:?SMTP_HOST is required}"
: "${SMTP_PORT:?SMTP_PORT is required}"
: "${OAUTH_GOOGLE_CLIENT_ID:?OAUTH_GOOGLE_CLIENT_ID is required}"
: "${OAUTH_GOOGLE_CLIENT_SECRET:?OAUTH_GOOGLE_CLIENT_SECRET is required}"
: "${OAUTH_GOOGLE_REDIRECT_URI:?OAUTH_GOOGLE_REDIRECT_URI is required}"
: "${AUTH_OAUTH_ALLOWED_REDIRECT_URIS:?AUTH_OAUTH_ALLOWED_REDIRECT_URIS is required}"
: "${SMARTAPI_SECRET_KEY:?SMARTAPI_SECRET_KEY is required}"
: "${REDIS_USER:?REDIS_USER is required}"
: "${REDIS_DB:?REDIS_DB is required}"
: "${REDIS_MAX_RETRIES:?REDIS_MAX_RETRIES is required}"
: "${REDIS_CACHE_TTL:?REDIS_CACHE_TTL is required}"

export GOMAXPROCS="${GOMAXPROCS:-1}"
export GOMEMLIMIT="${GOMEMLIMIT:-48MiB}"

PG_PID=""
REDIS_PID=""
SSO_PID=""
USER_PID=""
AGENT_PID=""
GOAL_PID=""
API_PID=""
NGINX_PID=""

shutdown() {
    trap - TERM INT
    log "shutting down"
    for pid in "$NGINX_PID" "$API_PID" "$GOAL_PID" "$AGENT_PID" "$USER_PID" "$SSO_PID" "$REDIS_PID" "$PG_PID"; do
        if [ -n "$pid" ]; then
            kill -TERM "$pid" 2>/dev/null || true
        fi
    done
    wait 2>/dev/null || true
}

trap 'shutdown; exit 0' TERM INT

wait_tcp() {
    local name="$1"
    local pid="$2"
    local port="$3"
    local attempts=120
    for ((i = 0; i < attempts; i++)); do
        if ! kill -0 "$pid" 2>/dev/null; then
            log "$name exited before opening port $port"
            exit 1
        fi
        if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
            exec 3>&- 3<&-
            return 0
        fi
        sleep 0.5
    done
    log "$name did not open port $port in time"
    exit 1
}

log "starting nginx on port $PORT"
mkdir -p "$LOGGER_FOLDER" /tmp/redis /var/run/postgresql
chown postgres:postgres /var/run/postgresql
sed "s/__PORT__/${PORT}/g" /app/nginx.conf.template > /tmp/nginx.conf
nginx -g 'daemon off;' -c /tmp/nginx.conf &
NGINX_PID=$!
wait_tcp nginx "$NGINX_PID" "$PORT"

log "starting embedded PostgreSQL and Redis"
redis-server \
    --bind 127.0.0.1 \
    --port 6379 \
    --requirepass "$REDIS_PASSWORD" \
    --dir /tmp/redis \
    --save "" \
    --appendonly no \
    --maxmemory 24mb \
    --maxmemory-policy noeviction \
    --daemonize no &
REDIS_PID=$!

gosu postgres postgres -D "$PGDATA" -p "$POSTGRES_PORT" &
PG_PID=$!

for ((i = 0; i < 80; i++)); do
    if gosu postgres pg_isready -h 127.0.0.1 -p "$POSTGRES_PORT" -U postgres >/dev/null 2>&1; then
        break
    fi
    sleep 0.25
done

if ! gosu postgres pg_isready -h 127.0.0.1 -p "$POSTGRES_PORT" -U postgres >/dev/null 2>&1; then
    log "PostgreSQL did not become ready"
    exit 1
fi

for ((i = 0; i < 60; i++)); do
    if REDISCLI_AUTH="$REDIS_PASSWORD" redis-cli -h 127.0.0.1 -p 6379 ping 2>/dev/null | grep -q PONG; then
        break
    fi
    sleep 0.25
done

if ! REDISCLI_AUTH="$REDIS_PASSWORD" redis-cli -h 127.0.0.1 -p 6379 ping 2>/dev/null | grep -q PONG; then
    log "Redis did not become ready"
    exit 1
fi

log "starting backend services"
/app/bin/sso &
SSO_PID=$!
/app/bin/user &
USER_PID=$!
/app/bin/agent &
AGENT_PID=$!
/app/bin/goal &
GOAL_PID=$!

wait_tcp sso "$SSO_PID" "$SSO_GRPC_PORT"
wait_tcp user "$USER_PID" "$USER_GRPC_PORT"
wait_tcp agent "$AGENT_PID" "$AGENT_GRPC_PORT"
wait_tcp goal "$GOAL_PID" "$GOAL_GRPC_PORT"

/app/bin/api &
API_PID=$!
wait_tcp api "$API_PID" 18080

log "all services are up"
set +e
wait -n "$NGINX_PID" "$API_PID" "$GOAL_PID" "$AGENT_PID" "$USER_PID" "$SSO_PID" "$REDIS_PID" "$PG_PID"
status=$?
set -e

log "a process exited unexpectedly (status=$status)"
shutdown
exit 1
