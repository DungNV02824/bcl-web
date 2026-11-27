package models

import "strings"

// RegisterRequest là body của POST /api/v1/auth/register.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	FullName string `json:"full_name" binding:"required,notblank,max=255"`
}

// LoginRequest là body của POST /api/v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,max=72"`
}

// AuthResponse là data trả về sau khi đăng ký / đăng nhập thành công.
type AuthResponse struct {
	User        UserResponse `json:"user"`
	AccessToken string       `json:"access_token"`
	// ExpiresIn là thời gian sống của token, tính bằng giây.
	ExpiresIn int64 `json:"expires_in"`
}

// Normalize chuẩn hoá dữ liệu trước khi validate: bỏ khoảng trắng thừa, email về chữ thường.
func (r *RegisterRequest) Normalize() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.FullName = strings.TrimSpace(r.FullName)
}

// Normalize chuẩn hoá dữ liệu trước khi validate.
func (r *LoginRequest) Normalize() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}
