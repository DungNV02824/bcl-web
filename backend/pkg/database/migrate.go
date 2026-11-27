package database

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	// Đăng ký driver "pgx5" cho golang-migrate.
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// MigrateResult mô tả trạng thái sau khi chạy migration.
type MigrateResult struct {
	Version uint
	Dirty   bool
	Changed bool
}

// Migrate chạy toàn bộ migration "up" từ filesystem fsys (ví dụ embed.FS)
// lên database dsn (postgres:// hoặc postgresql://).
func Migrate(fsys fs.FS, dsn string) (MigrateResult, error) {
	src, err := iofs.New(fsys, ".")
	if err != nil {
		return MigrateResult{}, fmt.Errorf("database: open migrations: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, toMigrateURL(dsn))
	if err != nil {
		return MigrateResult{}, fmt.Errorf("database: init migrate: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	changed := true
	if err := m.Up(); err != nil {
		if !errors.Is(err, migrate.ErrNoChange) {
			return MigrateResult{}, fmt.Errorf("database: migrate up: %w", err)
		}
		changed = false
	}

	version, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return MigrateResult{}, fmt.Errorf("database: migrate version: %w", err)
	}
	return MigrateResult{Version: version, Dirty: dirty, Changed: changed}, nil
}

// toMigrateURL đổi scheme postgres:// sang pgx5:// mà driver golang-migrate pgx/v5 yêu cầu.
func toMigrateURL(dsn string) string {
	for _, prefix := range []string{"postgres://", "postgresql://"} {
		if strings.HasPrefix(dsn, prefix) {
			return "pgx5://" + strings.TrimPrefix(dsn, prefix)
		}
	}
	return dsn
}
