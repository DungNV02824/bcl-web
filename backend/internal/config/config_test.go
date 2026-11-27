package config

import (
	"strings"
	"testing"
	"time"
)

// clearEnv đặt các biến về rỗng để test không bị ảnh hưởng bởi môi trường máy.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"APP_ENV", "APP_NAME", "APP_VERSION", "HTTP_HOST", "HTTP_PORT",
		"HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"DB_MAX_CONNS", "DB_MIN_CONNS", "AUTO_MIGRATE",
		"JWT_SECRET", "JWT_EXPIRES_IN", "CORS_ALLOWED_ORIGINS", "LOG_LEVEL",
	} {
		t.Setenv(k, "")
	}
}

func TestFromEnv_Defaults(t *testing.T) {
	clearEnv(t)

	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if cfg.App.Env != "development" || cfg.HTTP.Port != 8080 || cfg.JWT.ExpiresIn != 24*time.Hour {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	if got := cfg.HTTP.Addr(); got != "0.0.0.0:8080" {
		t.Errorf("Addr() = %q", got)
	}
	if want := "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable"; cfg.DB.DSN() != want {
		t.Errorf("DSN() = %q, want %q", cfg.DB.DSN(), want)
	}
}

func TestFromEnv_Overrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("JWT_EXPIRES_IN", "2h")
	t.Setenv("AUTO_MIGRATE", "false")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://a.com, http://b.com ,")
	t.Setenv("DB_PASSWORD", "p@ss/word")

	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if cfg.HTTP.Port != 9090 || cfg.JWT.ExpiresIn != 2*time.Hour || cfg.DB.AutoMigrate {
		t.Errorf("overrides not applied: %+v", cfg)
	}
	if len(cfg.CORS.AllowedOrigins) != 2 || cfg.CORS.AllowedOrigins[1] != "http://b.com" {
		t.Errorf("unexpected origins: %v", cfg.CORS.AllowedOrigins)
	}
	if !strings.Contains(cfg.DB.DSN(), "p%40ss%2Fword") {
		t.Errorf("password not escaped in DSN: %s", cfg.DB.DSN())
	}
}

func TestFromEnv_InvalidValues(t *testing.T) {
	clearEnv(t)
	t.Setenv("HTTP_PORT", "abc")
	t.Setenv("JWT_EXPIRES_IN", "1day")

	_, err := FromEnv()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, key := range []string{"HTTP_PORT", "JWT_EXPIRES_IN"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error should mention %s: %v", key, err)
		}
	}
}

func TestFromEnv_ProductionRejectsDefaultSecret(t *testing.T) {
	clearEnv(t)
	t.Setenv("APP_ENV", "production")

	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %v", err)
	}

	t.Setenv("JWT_SECRET", strings.Repeat("x", MinProductionJWTSecretLength))
	if _, err := FromEnv(); err != nil {
		t.Fatalf("unexpected error with strong secret: %v", err)
	}
}
