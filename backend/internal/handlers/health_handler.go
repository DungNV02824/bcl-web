package handlers

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/utils"
)

// Pinger là bất kỳ thứ gì kiểm tra được kết nối DB (ví dụ *pgxpool.Pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthResponse là data của GET /api/v1/health.
type HealthResponse struct {
	Status  string `json:"status"`
	DB      string `json:"db"`
	Version string `json:"version"`
}

// HealthHandler phục vụ endpoint kiểm tra sức khoẻ hệ thống.
type HealthHandler struct {
	db      Pinger
	version string
	timeout time.Duration
}

// NewHealthHandler tạo HealthHandler. db có thể nil (khi đó db = "down").
func NewHealthHandler(db Pinger, version string) *HealthHandler {
	return &HealthHandler{db: db, version: version, timeout: 2 * time.Second}
}

// Check godoc
// GET /api/v1/health — luôn trả 200 khi process còn sống; trường db cho biết
// trạng thái kết nối PostgreSQL ("ok" | "down").
func (h *HealthHandler) Check(c *gin.Context) {
	dbStatus := "down"
	if h.db != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
		defer cancel()
		if err := h.db.Ping(ctx); err == nil {
			dbStatus = "ok"
		} else {
			_ = c.Error(err)
		}
	}

	utils.OK(c, HealthResponse{Status: "ok", DB: dbStatus, Version: h.version})
}
