package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/utils"
)

// Recovery bắt panic trong handler, ghi log kèm stack trace và trả về
// response lỗi 500 theo envelope chuẩn.
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				// http.ErrAbortHandler là tín hiệu chủ động huỷ response của net/http:
				// để net/http tự xử lý (không log như lỗi, không ghi body).
				if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(rec)
				}
				log.ErrorContext(c.Request.Context(), "panic recovered",
					slog.String("request_id", RequestIDFrom(c)),
					slog.Any("panic", rec),
					slog.String("stack", string(debug.Stack())),
				)
				if c.Writer.Written() {
					c.Abort()
					return
				}
				utils.Error(c, utils.ErrInternal(fmt.Errorf("panic: %v", rec)))
			}
		}()
		c.Next()
	}
}
