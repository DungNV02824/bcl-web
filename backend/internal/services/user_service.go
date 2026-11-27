package services

import (
	"context"
	"errors"

	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/repositories"
	"bcl-web/backend/internal/utils"
)

// Actor là người đang thực hiện request (lấy từ JWT).
type Actor struct {
	ID   int64
	Role string
}

// IsAdmin cho biết actor có quyền admin hay không.
func (a Actor) IsAdmin() bool {
	return a.Role == models.RoleAdmin
}

// UserService cung cấp các thao tác đọc thông tin người dùng.
type UserService interface {
	List(ctx context.Context, params models.PaginationParams) ([]models.User, int64, error)
	// GetByID trả về user theo id. Admin xem được mọi user, user thường chỉ xem được chính mình.
	GetByID(ctx context.Context, actor Actor, id int64) (*models.User, error)
}

type userService struct {
	users repositories.UserRepository
}

// NewUserService tạo UserService.
func NewUserService(users repositories.UserRepository) UserService {
	return &userService{users: users}
}

func (s *userService) List(ctx context.Context, params models.PaginationParams) ([]models.User, int64, error) {
	users, total, err := s.users.List(ctx, params.Limit(), params.Offset())
	if err != nil {
		return nil, 0, utils.ErrInternal(err)
	}
	return users, total, nil
}

func (s *userService) GetByID(ctx context.Context, actor Actor, id int64) (*models.User, error) {
	if !actor.IsAdmin() && actor.ID != id {
		return nil, utils.ErrForbidden("Bạn không có quyền xem thông tin người dùng này")
	}

	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.ErrNotFound("Không tìm thấy người dùng")
		}
		return nil, utils.ErrInternal(err)
	}
	return user, nil
}
