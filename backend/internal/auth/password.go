package auth

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// BcryptCost là cost dùng khi băm mật khẩu (10 = bcrypt.DefaultCost).
const BcryptCost = bcrypt.DefaultCost

// ErrPasswordTooLong — bcrypt chỉ hỗ trợ tối đa 72 byte.
var ErrPasswordTooLong = errors.New("auth: password exceeds 72 bytes")

// HashPassword băm mật khẩu bằng bcrypt.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return "", ErrPasswordTooLong
		}
		return "", fmt.Errorf("auth: hash password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword so sánh mật khẩu với hash, trả về true nếu khớp.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
