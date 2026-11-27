package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("Secret@123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "Secret@123" || !strings.HasPrefix(hash, "$2a$10$") {
		t.Fatalf("unexpected hash format: %q", hash)
	}
	if !CheckPassword(hash, "Secret@123") {
		t.Error("expected password to match")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Error("expected wrong password to fail")
	}
	if CheckPassword("not-a-hash", "Secret@123") {
		t.Error("expected invalid hash to fail")
	}
}

func TestHashPassword_TooLong(t *testing.T) {
	_, err := HashPassword(strings.Repeat("a", 73))
	if !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("expected ErrPasswordTooLong, got %v", err)
	}
}
