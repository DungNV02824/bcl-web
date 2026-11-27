// Package routes khởi tạo Gin engine và khai báo toàn bộ route của API.
package routes

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/handlers"
	"bcl-web/backend/internal/middleware"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/utils"
)

// APIPrefix là prefix chung của mọi endpoint.
const APIPrefix = "/api/v1"

// trustedProxies: chỉ tin header X-Forwarded-For từ loopback và mạng nội bộ
// (nginx / docker network), để c.ClientIP() trả đúng IP client.
var trustedProxies = []string{
	"127.0.0.0/8", "::1/128",
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16",
}

// Deps gom các phụ thuộc cần để dựng router.
type Deps struct {
	Logger         *slog.Logger
	Tokens         auth.TokenManager
	AllowedOrigins []string

	Health *handlers.HealthHandler
	Auth   *handlers.AuthHandler
	Users  *handlers.UserHandler
}

// NewRouter tạo gin.Engine với middleware toàn cục và đăng ký route.
func NewRouter(deps Deps) *gin.Engine {
	r := gin.New()
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		deps.Logger.Warn("set trusted proxies failed", slog.Any("error", err))
	}

	r.Use(
		middleware.RequestID(),
		middleware.Logger(deps.Logger),
		middleware.Recovery(deps.Logger),
		middleware.CORS(deps.AllowedOrigins),
	)

	r.NoRoute(func(c *gin.Context) {
		utils.Error(c, utils.ErrNotFound("Không tìm thấy endpoint"))
	})

	Register(r, deps)
	return r
}

// Register khai báo các nhóm route dưới /api/v1.
func Register(r *gin.Engine, deps Deps) {
	api := r.Group(APIPrefix)

	api.GET("/health", deps.Health.Check)

	authMW := middleware.Auth(deps.Tokens)

	authGroup := api.Group("/auth")
	{
		authGroup.POST("/register", deps.Auth.Register)
		authGroup.POST("/login", deps.Auth.Login)
		authGroup.GET("/me", authMW, deps.Auth.Me)
	}

	users := api.Group("/users", authMW)
	{
		users.GET("", middleware.RequireRole(models.RoleAdmin), deps.Users.List)
		users.GET("/:id", deps.Users.GetByID)
	}
}
