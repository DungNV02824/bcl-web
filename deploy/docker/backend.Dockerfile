# syntax=docker/dockerfile:1
# =============================================================================
# Backend (Go + Gin) — multi-stage build
# Build context: ./backend   (xem docker-compose.yml)
#   docker build -f deploy/docker/backend.Dockerfile backend
# =============================================================================

# ---------- Stage 1: build ----------
FROM golang:1.27-alpine AS builder

WORKDIR /src

# git cần cho một số module; ca-certificates để tải module qua HTTPS
RUN apk add --no-cache git ca-certificates

# Tải dependency trước để tận dụng cache layer
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ENV CGO_ENABLED=0 \
    GOOS=linux

# Binary tĩnh, bỏ symbol debug; migrations được embed sẵn trong binary
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---------- Stage 2: runtime ----------
FROM alpine:3.20

# ca-certificates: gọi HTTPS ra ngoài; tzdata: hỗ trợ múi giờ (TZ)
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app -H -s /sbin/nologin app

WORKDIR /app

COPY --from=builder --chown=app:app /out/server /app/server

ARG APP_VERSION=0.1.0
ENV APP_ENV=production \
    APP_VERSION=${APP_VERSION} \
    HTTP_HOST=0.0.0.0 \
    HTTP_PORT=8080 \
    TZ=Asia/Ho_Chi_Minh

USER app

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/server"]
