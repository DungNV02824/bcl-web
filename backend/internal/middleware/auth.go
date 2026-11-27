package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/utils"
)

// Auth yêu cầu header "Authorization: Bearer <token>" hợp lệ.
// Khi thành công, user id / email / role được lưu vào context
// (đọc bằng CurrentUserID, CurrentUserEmail, CurrentUserRole).
func Auth(tokens auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			utils.Error(c, utils.ErrUnauthorized("Thiếu hoặc sai định dạng access token"))
			return
		}

		claims, err := tokens.Parse(token)
		if err != nil {
			msg := "Access token không hợp lệ"
			if errors.Is(err, auth.ErrExpiredToken) {
				msg = "Access token đã hết hạn"
			}
			utils.Error(c, utils.ErrUnauthorized(msg))
			return
		}

		userID, err := claims.UserID()
		if err != nil {
			utils.Error(c, utils.ErrUnauthorized("Access token không hợp lệ"))
			return
		}

		c.Set(ctxKeyUserID, userID)
		c.Set(ctxKeyUserEmail, claims.Email)
		c.Set(ctxKeyUserRole, claims.Role)
		c.Next()
	}
}

// RequireRole chỉ cho phép user có một trong các role chỉ định. Phải đặt sau Auth.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		if _, ok := CurrentUserID(c); !ok {
			utils.Error(c, utils.ErrUnauthorized("Chưa xác thực"))
			return
		}
		if _, ok := allowed[CurrentUserRole(c)]; !ok {
			utils.Error(c, utils.ErrForbidden("Bạn không có quyền truy cập tài nguyên này"))
			return
		}
		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(strings.TrimSpace(header), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}
