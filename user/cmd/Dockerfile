FROM golang:1.26.9-bookworm AS builder

WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux

# Зеркала Go-прокси: proxy.golang.org/sum.golang.org недоступны из этой сети.
ARG GOPROXY=https://goproxy.ru,https://goproxy.io,https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
ENV GOSUMDB="sum.golang.org https://goproxy.ru/sumdb/sum.golang.org"

COPY go.work go.work.sum ./
COPY platform/go.mod platform/go.sum ./platform/
COPY shared/go.mod   shared/go.sum   ./shared/
COPY sso/go.mod      sso/go.sum      ./sso/
COPY agent/go.mod    agent/go.sum    ./agent/
COPY api/go.mod      api/go.sum      ./api/
COPY user/go.mod                     ./user/
COPY goal/go.mod      goal/go.sum     ./goal/
COPY bot/go.mod       bot/go.sum      ./bot/


# Download deps for the modules you actually build (user + its deps).
# go.work requires all listed modules to be present, so either download all,
# or use a filtered workspace (see Option B).
RUN --mount=type=cache,target=/go/pkg/mod \
    for m in platform shared sso agent api user goal bot; do (cd "$m" && go mod download) || exit 1; done

# Copy full source of everything the workspace lists.
COPY platform ./platform
COPY shared   ./shared
COPY sso      ./sso
COPY agent    ./agent
COPY api      ./api
COPY user     ./user
COPY goal     ./goal
COPY bot      ./bot

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/user ./user/cmd

FROM debian:bookworm-slim

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

WORKDIR /app
COPY --from=builder /out/user /app/user
EXPOSE 50053 9093
USER 65532:65532
ENTRYPOINT ["/app/user"]