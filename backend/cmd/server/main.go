// Command server là entrypoint của backend bcl-web.
//
// Trình tự khởi động: nạp config -> khởi tạo logger -> kết nối DB -> chạy migration
// (nếu AUTO_MIGRATE=true) -> dựng router -> chạy HTTP server và chờ tín hiệu
// SIGINT/SIGTERM để tắt êm (graceful shutdown).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/config"
	"bcl-web/backend/internal/handlers"
	"bcl-web/backend/internal/repositories"
	"bcl-web/backend/internal/routes"
	"bcl-web/backend/internal/server"
	"bcl-web/backend/internal/services"
	"bcl-web/backend/internal/validators"
	"bcl-web/backend/migrations"
	"bcl-web/backend/pkg/database"
	"bcl-web/backend/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(logger.Options{
		Level: cfg.Log.Level,
		JSON:  cfg.App.IsProduction(),
		Attrs: []slog.Attr{
			slog.String("app", cfg.App.Name),
			slog.String("version", cfg.App.Version),
			slog.String("env", cfg.App.Env),
		},
	})
	slog.SetDefault(log)

	if cfg.App.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
	validators.Register()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- Database ---
	pool, err := database.NewPool(ctx, database.Config{
		DSN:            cfg.DB.DSN(),
		MaxConns:       cfg.DB.MaxConns,
		MinConns:       cfg.DB.MinConns,
		ConnectRetries: 10,
		RetryInterval:  2 * time.Second,
	}, log)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("database connected", slog.String("host", cfg.DB.Host), slog.String("db", cfg.DB.Name))

	if cfg.DB.AutoMigrate {
		res, err := database.Migrate(migrations.FS, cfg.DB.DSN())
		if err != nil {
			return err
		}
		log.Info("migrations applied",
			slog.Uint64("schema_version", uint64(res.Version)),
			slog.Bool("changed", res.Changed),
			slog.Bool("dirty", res.Dirty),
		)
	}

	// --- Wiring: repository -> service -> handler ---
	tokens, err := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpiresIn)
	if err != nil {
		return err
	}

	userRepo := repositories.NewUserRepository(pool)
	authSvc := services.NewAuthService(userRepo, tokens)
	userSvc := services.NewUserService(userRepo)

	router := routes.NewRouter(routes.Deps{
		Logger:         log,
		Tokens:         tokens,
		AllowedOrigins: cfg.CORS.AllowedOrigins,
		Health:         handlers.NewHealthHandler(pool, cfg.App.Version),
		Auth:           handlers.NewAuthHandler(authSvc),
		Users:          handlers.NewUserHandler(userSvc),
	})

	// --- HTTP server ---
	srv := server.New(router, server.Options{
		Addr:         cfg.HTTP.Addr(),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	})

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.String("addr", srv.Addr()))
		serverErr <- srv.Start()
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			return err
		}
		return errors.New("http server stopped unexpectedly")
	case <-ctx.Done():
		// Huỷ đăng ký signal: nhấn Ctrl+C lần nữa sẽ dừng process ngay lập tức.
		stop()
		log.Info("shutdown signal received, draining connections",
			slog.Duration("timeout", cfg.HTTP.ShutdownTimeout))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	log.Info("server stopped gracefully")
	return nil
}
