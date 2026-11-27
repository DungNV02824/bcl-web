# Makefile cho backend bcl-web.
# Trên Windows: dùng Git Bash + make (ví dụ cài qua `choco install make` / `scoop install make`).

APP_NAME    := bcl-web
BIN_DIR     := bin
BIN         := $(BIN_DIR)/server
MAIN_PKG    := ./cmd/server
MIGRATIONS  := migrations

# Nạp .env (nếu có) để các lệnh migrate dùng chung cấu hình DB.
ifneq (,$(wildcard .env))
include .env
export
endif

DB_HOST     ?= localhost
DB_PORT     ?= 5432
DB_USER     ?= bcl
DB_PASSWORD ?= bcl_secret
DB_NAME     ?= bcl_web
DB_SSLMODE  ?= disable
DATABASE_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)
TEST_DATABASE_URL ?= $(DATABASE_URL)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Hiển thị danh sách lệnh
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

.PHONY: run
run: ## Chạy server (go run)
	go run $(MAIN_PKG)

.PHONY: dev
dev: ## Chạy server với hot reload (cần cài air: go install github.com/air-verse/air@latest)
	air -c .air.toml

.PHONY: build
build: ## Build binary vào bin/
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) $(MAIN_PKG)

.PHONY: test
test: ## Chạy unit test
	go test -race -count=1 ./...

.PHONY: test-short
test-short: ## Chạy unit test không bật -race (không cần CGO)
	go test -count=1 ./...

.PHONY: test-integration
test-integration: ## Chạy integration test với DB thật (TEST_DATABASE_URL)
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -tags integration -count=1 ./tests/...

.PHONY: cover
cover: ## Chạy test và xuất báo cáo coverage (coverage.html)
	go test -count=1 -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

.PHONY: fmt
fmt: ## Format code
	gofmt -s -w .

.PHONY: vet
vet: ## go vet (kể cả file integration)
	go vet ./...
	go vet -tags integration ./...

.PHONY: lint
lint: ## Lint bằng golangci-lint nếu có, ngược lại dùng go vet
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; else echo "golangci-lint chưa được cài, dùng go vet"; go vet ./...; fi

.PHONY: tidy
tidy: ## go mod tidy
	go mod tidy

.PHONY: migrate-up
migrate-up: ## Chạy migration up bằng migrate CLI (go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" up

.PHONY: migrate-down
migrate-down: ## Rollback 1 migration
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1

.PHONY: migrate-version
migrate-version: ## Xem version migration hiện tại
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" version

.PHONY: migrate-create
migrate-create: ## Tạo migration mới: make migrate-create name=create_orders_table
	@test -n "$(name)" || (echo "Thiếu name=..."; exit 1)
	migrate create -ext sql -dir $(MIGRATIONS) -seq -digits 6 $(name)

.PHONY: clean
clean: ## Xoá file build
	rm -rf $(BIN_DIR) tmp coverage.out coverage.html
