// Package middleware chứa các Gin middleware dùng chung:
// RequestID, Logger, Recovery, CORS, Auth (JWT) và RequireRole.
package middleware

import "github.com/gin-gonic/gin"

// Các key lưu trong gin.Context.
const (
	ctxKeyRequestID = "request_id"
	ctxKeyUserID    = "auth_user_id"
	ctxKeyUserEmail = "auth_user_email"
	ctxKeyUserRole  = "auth_user_role"
)

// RequestIDFrom trả về request id của request hiện tại (rỗng nếu chưa có).
func RequestIDFrom(c *gin.Context) string {
	return c.GetString(ctxKeyRequestID)
}

// CurrentUserID trả về id của user đã xác thực.
func CurrentUserID(c *gin.Context) (int64, bool) {
	v, ok := c.Get(ctxKeyUserID)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

// CurrentUserRole trả về role của user đã xác thực (rỗng nếu chưa xác thực).
func CurrentUserRole(c *gin.Context) string {
	return c.GetString(ctxKeyUserRole)
}

// CurrentUserEmail trả về email của user đã xác thực (rỗng nếu chưa xác thực).
func CurrentUserEmail(c *gin.Context) string {
	return c.GetString(ctxKeyUserEmail)
}
