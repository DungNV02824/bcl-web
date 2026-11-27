// Package logger khởi tạo *slog.Logger dùng chung cho ứng dụng.
package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// Options cấu hình logger.
type Options struct {
	// Level: debug | info | warn | error (mặc định info).
	Level string
	// JSON = true: ghi log dạng JSON (phù hợp production / log collector);
	// false: dạng text dễ đọc khi phát triển.
	JSON bool
	// Output mặc định là os.Stdout.
	Output io.Writer
	// Attrs được gắn vào mọi dòng log (ví dụ app, version, env).
	Attrs []slog.Attr
}

// New tạo logger theo Options.
func New(opts Options) *slog.Logger {
	out := opts.Output
	if out == nil {
		out = os.Stdout
	}

	handlerOpts := &slog.HandlerOptions{Level: ParseLevel(opts.Level)}

	var handler slog.Handler
	if opts.JSON {
		handler = slog.NewJSONHandler(out, handlerOpts)
	} else {
		handler = slog.NewTextHandler(out, handlerOpts)
	}
	if len(opts.Attrs) > 0 {
		handler = handler.WithAttrs(opts.Attrs)
	}
	return slog.New(handler)
}

// ParseLevel chuyển chuỗi sang slog.Level; giá trị không hợp lệ -> Info.
func ParseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
