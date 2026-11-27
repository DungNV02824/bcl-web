package handlers

import (
	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/middleware"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/services"
	"bcl-web/backend/internal/utils"
)

// UserHandler phục vụ các endpoint /api/v1/users/*.
type UserHandler struct {
	users services.UserService
}

// NewUserHandler tạo UserHandler.
func NewUserHandler(users services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// List — GET /api/v1/users?page=&page_size= (admin) -> danh sách user + meta phân trang.
func (h *UserHandler) List(c *gin.Context) {
	params := utils.ParsePagination(c)

	users, total, err := h.users.List(c.Request.Context(), params)
	if err != nil {
		utils.Error(c, err)
		return
	}
	utils.Paginated(c, models.ToUserResponses(users), models.NewPaginationMeta(params, total))
}

// GetByID — GET /api/v1/users/:id (Bearer) -> user.
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.Error(c, err)
		return
	}

	actorID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Error(c, utils.ErrUnauthorized("Chưa xác thực"))
		return
	}
	actor := services.Actor{ID: actorID, Role: middleware.CurrentUserRole(c)}

	user, err := h.users.GetByID(c.Request.Context(), actor, id)
	if err != nil {
		utils.Error(c, err)
		return
	}
	utils.OK(c, user.ToResponse())
}
