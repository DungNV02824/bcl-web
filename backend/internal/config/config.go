// Package config đọc cấu hình ứng dụng từ biến môi trường (có hỗ trợ file .env)
// kèm giá trị mặc định và kiểm tra tính hợp lệ.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// DefaultJWTSecret là secret mẫu; bị từ chối khi APP_ENV=production.
const DefaultJWTSecret = "change-me-in-production"

// MinProductionJWTSecretLength là độ dài tối thiểu của JWT_SECRET ở production.
const MinProductionJWTSecretLength = 32

// Config là toàn bộ cấu hình của backend.
type Config struct {
	App  AppConfig
	HTTP HTTPConfig
	DB   DBConfig
	JWT  JWTConfig
	CORS CORSConfig
	Log  LogConfig
}

// AppConfig — thông tin chung của ứng dụng.
type AppConfig struct {
	Env     string // development | staging | production | test
	Name    string
	Version string
}

// IsProduction cho biết đang chạy ở môi trường production.
func (a AppConfig) IsProduction() bool {
	return a.Env == "production"
}

// HTTPConfig — cấu hình HTTP server.
type HTTPConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// Addr trả về địa chỉ host:port để lắng nghe.
func (h HTTPConfig) Addr() string {
	return net.JoinHostPort(h.Host, strconv.Itoa(h.Port))
}

// DBConfig — cấu hình PostgreSQL.
type DBConfig struct {
	Host        string
	Port        int
	User        string
	Password    string
	Name        string
	SSLMode     string
	MaxConns    int32
	MinConns    int32
	AutoMigrate bool
}

// DSN trả về connection string dạng URL (user/password đã được escape).
func (d DBConfig) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
		Host:     net.JoinHostPort(d.Host, strconv.Itoa(d.Port)),
		Path:     "/" + d.Name,
		RawQuery: url.Values{"sslmode": []string{d.SSLMode}}.Encode(),
	}
	return u.String()
}

// JWTConfig — cấu hình access token.
type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

// CORSConfig — danh sách origin được phép gọi API.
type CORSConfig struct {
	AllowedOrigins []string
}

// LogConfig — cấu hình log.
type LogConfig struct {
	Level string
}

// Load nạp file .env (nếu có, không ghi đè biến môi trường đã tồn tại),
// đọc cấu hình từ env và validate.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("config: load .env: %w", err)
	}
	return FromEnv()
}

// FromEnv đọc cấu hình từ biến môi trường hiện tại (không đọc file .env).
func FromEnv() (*Config, error) {
	p := &parser{}

	cfg := &Config{
		App: AppConfig{
			Env:     strings.ToLower(p.str("APP_ENV", "development")),
			Name:    p.str("APP_NAME", "bcl-web"),
			Version: p.str("APP_VERSION", "0.1.0"),
		},
		HTTP: HTTPConfig{
			Host:            p.str("HTTP_HOST", "0.0.0.0"),
			Port:            p.int("HTTP_PORT", 8080),
			ReadTimeout:     p.duration("HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    p.duration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout: p.duration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		DB: DBConfig{
			Host:        p.str("DB_HOST", "localhost"),
			Port:        p.int("DB_PORT", 5432),
			User:        p.str("DB_USER", "bcl"),
			Password:    p.str("DB_PASSWORD", "bcl_secret"),
			Name:        p.str("DB_NAME", "bcl_web"),
			SSLMode:     p.str("DB_SSLMODE", "disable"),
			MaxConns:    int32(p.int("DB_MAX_CONNS", 10)),
			MinConns:    int32(p.int("DB_MIN_CONNS", 2)),
			AutoMigrate: p.bool("AUTO_MIGRATE", true),
		},
		JWT: JWTConfig{
			Secret:    p.str("JWT_SECRET", DefaultJWTSecret),
			ExpiresIn: p.duration("JWT_EXPIRES_IN", 24*time.Hour),
		},
		CORS: CORSConfig{
			AllowedOrigins: p.list("CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173"}),
		},
		Log: LogConfig{
			Level: strings.ToLower(p.str("LOG_LEVEL", "info")),
		},
	}

	if err := errors.Join(p.errs...); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

// Validate kiểm tra các ràng buộc giữa các giá trị cấu hình.
func (c *Config) Validate() error {
	var errs []error

	switch c.App.Env {
	case "development", "staging", "production", "test":
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be one of development|staging|production|test, got %q", c.App.Env))
	}

	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("HTTP_PORT must be in 1..65535, got %d", c.HTTP.Port))
	}
	if c.HTTP.ReadTimeout <= 0 || c.HTTP.WriteTimeout <= 0 || c.HTTP.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_*_TIMEOUT values must be positive"))
	}

	if c.DB.Host == "" || c.DB.User == "" || c.DB.Name == "" {
		errs = append(errs, errors.New("DB_HOST, DB_USER and DB_NAME are required"))
	}
	if c.DB.Port < 1 || c.DB.Port > 65535 {
		errs = append(errs, fmt.Errorf("DB_PORT must be in 1..65535, got %d", c.DB.Port))
	}
	if c.DB.MaxConns < 1 {
		errs = append(errs, fmt.Errorf("DB_MAX_CONNS must be >= 1, got %d", c.DB.MaxConns))
	}
	if c.DB.MinConns < 0 || c.DB.MinConns > c.DB.MaxConns {
		errs = append(errs, fmt.Errorf("DB_MIN_CONNS must be in 0..DB_MAX_CONNS, got %d", c.DB.MinConns))
	}

	if c.JWT.Secret == "" {
		errs = append(errs, errors.New("JWT_SECRET is required"))
	}
	if c.JWT.ExpiresIn <= 0 {
		errs = append(errs, errors.New("JWT_EXPIRES_IN must be positive"))
	}
	if c.App.IsProduction() {
		if c.JWT.Secret == DefaultJWTSecret {
			errs = append(errs, errors.New("JWT_SECRET must be changed from the default value in production"))
		} else if len(c.JWT.Secret) < MinProductionJWTSecretLength {
			errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d characters in production", MinProductionJWTSecretLength))
		}
	}

	switch c.Log.Level {
	case "debug", "info", "warn", "warning", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be one of debug|info|warn|error, got %q", c.Log.Level))
	}

	return errors.Join(errs...)
}

// parser gom lỗi parse để báo một lần cho tất cả biến sai.
type parser struct {
	errs []error
}

func (p *parser) str(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return def
}

func (p *parser) int(key string, def int) int {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		p.errs = append(p.errs, fmt.Errorf("%s: invalid integer %q", key, raw))
		return def
	}
	return v
}

func (p *parser) bool(key string, def bool) bool {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		p.errs = append(p.errs, fmt.Errorf("%s: invalid boolean %q", key, raw))
		return def
	}
	return v
}

func (p *parser) duration(key string, def time.Duration) time.Duration {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		p.errs = append(p.errs, fmt.Errorf("%s: invalid duration %q (example: 15s, 24h)", key, raw))
		return def
	}
	return v
}

func (p *parser) list(key string, def []string) []string {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return def
	}
	return out
}
