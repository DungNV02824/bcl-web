// Package services chứa logic nghiệp vụ. Service chỉ phụ thuộc vào interface
// của repository và trả về *utils.AppError cho các lỗi nghiệp vụ.
package services

import (
	"context"
	"errors"
	"strings"
	"sync"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/repositories"
	"bcl-web/backend/internal/utils"
)

// AuthService xử lý đăng ký, đăng nhập và lấy thông tin người dùng hiện tại.
type AuthService interface {
	Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error)
	Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error)
	Me(ctx context.Context, userID int64) (*models.User, error)
}

type authService struct {
	users  repositories.UserRepository
	tokens auth.TokenManager
}

// NewAuthService tạo AuthService.
func NewAuthService(users repositories.UserRepository, tokens auth.TokenManager) AuthService {
	return &authService{users: users, tokens: tokens}
}

var errInvalidCredentials = utils.ErrUnauthorized("Email hoặc mật khẩu không đúng")

// dummyHash dùng để so sánh khi email không tồn tại, giúp thời gian phản hồi
// tương đương trường hợp sai mật khẩu (giảm nguy cơ dò email qua timing).
var (
	dummyHashOnce sync.Once
	dummyHash     string
)

func getDummyHash() string {
	dummyHashOnce.Do(func() {
		dummyHash, _ = auth.HashPassword("dummy-password-for-timing")
	})
	return dummyHash
}

// NormalizeEmail chuẩn hoá email: bỏ khoảng trắng và chuyển về chữ thường.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *authService) Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrPasswordTooLong) {
			return nil, utils.ErrValidation(map[string]string{"password": "Mật khẩu tối đa 72 byte"})
		}
		return nil, utils.ErrInternal(err)
	}

	user := &models.User{
		Email:        NormalizeEmail(req.Email),
		PasswordHash: hash,
		FullName:     strings.TrimSpace(req.FullName),
		Role:         models.RoleUser,
	}
	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repositories.ErrConflict) {
			return nil, utils.ErrConflict("Email đã được sử dụng").
				WithDetails(map[string]string{"email": "Email đã được sử dụng"})
		}
		return nil, utils.ErrInternal(err)
	}

	return s.issueToken(user)
}

func (s *authService) Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
	user, err := s.users.GetByEmail(ctx, NormalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			auth.CheckPassword(getDummyHash(), req.Password)
			return nil, errInvalidCredentials
		}
		return nil, utils.ErrInternal(err)
	}

	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		return nil, errInvalidCredentials
	}

	return s.issueToken(user)
}

func (s *authService) Me(ctx context.Context, userID int64) (*models.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			// Token hợp lệ nhưng user đã bị xoá.
			return nil, utils.ErrUnauthorized("Tài khoản không tồn tại")
		}
		return nil, utils.ErrInternal(err)
	}
	return user, nil
}

func (s *authService) issueToken(user *models.User) (*models.AuthResponse, error) {
	token, _, err := s.tokens.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, utils.ErrInternal(err)
	}
	return &models.AuthResponse{
		User:        user.ToResponse(),
		AccessToken: token,
		ExpiresIn:   int64(s.tokens.TTL().Seconds()),
	}, nil
}
