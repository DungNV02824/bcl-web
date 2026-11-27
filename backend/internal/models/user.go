// Package models chứa các struct domain và DTO (request/response) dùng chung giữa các tầng.
package models

import "time"

// Các vai trò người dùng hợp lệ (khớp với CHECK constraint trong DB).
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User là entity ánh xạ bảng users.
// PasswordHash không bao giờ được serialize ra JSON.
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// IsAdmin cho biết user có quyền quản trị hay không.
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// UserResponse là dạng public của User trả về cho client.
type UserResponse struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToResponse chuyển User sang UserResponse (thời gian chuẩn hoá về UTC).
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		FullName:  u.FullName,
		Role:      u.Role,
		CreatedAt: u.CreatedAt.UTC(),
		UpdatedAt: u.UpdatedAt.UTC(),
	}
}

// ToUserResponses chuyển danh sách User sang danh sách UserResponse (luôn khác nil).
func ToUserResponses(users []User) []UserResponse {
	out := make([]UserResponse, 0, len(users))
	for i := range users {
		out = append(out, users[i].ToResponse())
	}
	return out
}
