package handlers

import (
	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/middleware"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/services"
	"bcl-web/backend/internal/utils"
)

// AuthHandler phục vụ các endpoint /api/v1/auth/*.
type AuthHandler struct {
	auth services.AuthService
}

// NewAuthHandler tạo AuthHandler.
func NewAuthHandler(auth services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register — POST /api/v1/auth/register -> 201 {user, access_token, expires_in}.
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := bindJSON(c, &req); err != nil {
		utils.Error(c, err)
		return
	}

	res, err := h.auth.Register(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, err)
		return
	}
	utils.Created(c, res)
}

// Login — POST /api/v1/auth/login -> 200 {user, access_token, expires_in}.
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := bindJSON(c, &req); err != nil {
		utils.Error(c, err)
		return
	}

	res, err := h.auth.Login(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, err)
		return
	}
	utils.OK(c, res)
}

// Me — GET /api/v1/auth/me (Bearer) -> user hiện tại.
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Error(c, utils.ErrUnauthorized("Chưa xác thực"))
		return
	}

	user, err := h.auth.Me(c.Request.Context(), userID)
	if err != nil {
		utils.Error(c, err)
		return
	}
	utils.OK(c, user.ToResponse())
}
