// Package server bọc http.Server với timeout cấu hình được và graceful shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Options cấu hình HTTP server.
type Options struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// Server là HTTP server của ứng dụng.
type Server struct {
	httpServer *http.Server
}

// New tạo Server với handler và các tuỳ chọn.
func New(handler http.Handler, opts Options) *Server {
	idle := opts.IdleTimeout
	if idle <= 0 {
		idle = 60 * time.Second
	}
	return &Server{
		httpServer: &http.Server{
			Addr:              opts.Addr,
			Handler:           handler,
			ReadTimeout:       opts.ReadTimeout,
			ReadHeaderTimeout: 5 * time.Second,
			WriteTimeout:      opts.WriteTimeout,
			IdleTimeout:       idle,
			MaxHeaderBytes:    1 << 20, // 1 MiB
		},
	}
}

// Addr trả về địa chỉ lắng nghe.
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

// Start bắt đầu lắng nghe và chặn cho tới khi server dừng.
// Trả về nil khi server dừng do Shutdown.
func (s *Server) Start() error {
	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server: listen: %w", err)
	}
	return nil
}

// Shutdown dừng nhận kết nối mới và chờ các request đang xử lý hoàn tất
// (tối đa tới khi ctx hết hạn).
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server: shutdown: %w", err)
	}
	return nil
}
