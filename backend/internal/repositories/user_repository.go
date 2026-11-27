// Package repositories là tầng truy cập dữ liệu. Mỗi repository khai báo một
// interface (để service phụ thuộc và dễ mock khi test) và một cài đặt PostgreSQL.
package repositories

import (
	"context"
	"errors"

	"bcl-web/backend/internal/models"
)

// Lỗi chuẩn của tầng repository; service sẽ dịch sang AppError tương ứng.
var (
	ErrNotFound = errors.New("repository: record not found")
	ErrConflict = errors.New("repository: record already exists")
)

// UserRepository định nghĩa các thao tác dữ liệu với bảng users.
type UserRepository interface {
	// Create thêm user mới và gán lại ID, CreatedAt, UpdatedAt.
	// Trả về ErrConflict nếu email đã tồn tại.
	Create(ctx context.Context, user *models.User) error
	// GetByID trả về ErrNotFound nếu không tồn tại.
	GetByID(ctx context.Context, id int64) (*models.User, error)
	// GetByEmail trả về ErrNotFound nếu không tồn tại. Email cần được chuẩn hoá (lowercase) trước.
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	// List trả về một trang user (mới nhất trước) và tổng số user.
	List(ctx context.Context, limit, offset int) ([]models.User, int64, error)
}
