// Package database cung cấp helper kết nối PostgreSQL (pgxpool) và chạy migration.
// Package không phụ thuộc vào code nghiệp vụ nên có thể tái sử dụng.
package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config cấu hình connection pool.
type Config struct {
	// DSN dạng postgres://user:pass@host:port/db?sslmode=disable
	DSN      string
	MaxConns int32
	MinConns int32
	// ConnectRetries: số lần thử ping khi khởi động (hữu ích khi DB container chưa sẵn sàng).
	ConnectRetries int
	// RetryInterval: thời gian chờ giữa các lần thử.
	RetryInterval time.Duration
}

// NewPool tạo pgxpool.Pool và ping tới khi thành công hoặc hết số lần thử.
func NewPool(ctx context.Context, cfg Config, log *slog.Logger) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("database: parse dsn: %w", err)
	}
	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns >= 0 && cfg.MinConns <= poolCfg.MaxConns {
		poolCfg.MinConns = cfg.MinConns
	}
	poolCfg.MaxConnLifetime = time.Hour
	poolCfg.MaxConnIdleTime = 30 * time.Minute
	poolCfg.HealthCheckPeriod = time.Minute
	poolCfg.ConnConfig.ConnectTimeout = 5 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	retries := max(cfg.ConnectRetries, 1)
	interval := cfg.RetryInterval
	if interval <= 0 {
		interval = 2 * time.Second
	}

	for attempt := 1; ; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return pool, nil
		}
		if attempt >= retries {
			break
		}
		if log != nil {
			log.Warn("database not ready, retrying",
				slog.Int("attempt", attempt),
				slog.Int("max_attempts", retries),
				slog.Any("error", err),
			)
		}
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, fmt.Errorf("database: connect canceled: %w", ctx.Err())
		case <-time.After(interval):
		}
	}

	pool.Close()
	return nil, fmt.Errorf("database: ping failed after %d attempts: %w", retries, err)
}
