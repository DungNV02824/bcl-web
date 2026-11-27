package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestManager(t *testing.T, ttl time.Duration) *JWTManager {
	t.Helper()
	m, err := NewJWTManager("test-secret-0123456789", ttl)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}
	return m
}

func TestNewJWTManager_Validation(t *testing.T) {
	if _, err := NewJWTManager("", time.Hour); err == nil {
		t.Error("expected error for empty secret")
	}
	if _, err := NewJWTManager("secret", 0); err == nil {
		t.Error("expected error for zero ttl")
	}
}

func TestJWT_GenerateAndParse(t *testing.T) {
	m := newTestManager(t, time.Hour)

	token, expiresAt, err := m.Generate(42, "a@b.com", "admin")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if time.Until(expiresAt) <= 59*time.Minute {
		t.Errorf("unexpected expiresAt %v", expiresAt)
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.Subject != "42" || claims.Email != "a@b.com" || claims.Role != "admin" {
		t.Errorf("unexpected claims: %+v", claims)
	}
	id, err := claims.UserID()
	if err != nil || id != 42 {
		t.Errorf("UserID() = %d, %v", id, err)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Error("iat/exp must be set")
	}
}

func TestJWT_Expired(t *testing.T) {
	m := newTestManager(t, time.Minute)
	m.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	token, _, err := m.Generate(1, "a@b.com", "user")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	m.now = time.Now

	if _, err := m.Parse(token); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
}

func TestJWT_WrongSecret(t *testing.T) {
	m1 := newTestManager(t, time.Hour)
	m2, _ := NewJWTManager("another-secret", time.Hour)

	token, _, _ := m1.Generate(1, "a@b.com", "user")
	if _, err := m2.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestJWT_RejectsOtherAlgorithms(t *testing.T) {
	m := newTestManager(t, time.Hour)

	claims := Claims{
		Email: "a@b.com",
		Role:  "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	// Token "none" không có chữ ký phải bị từ chối.
	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none: %v", err)
	}
	if _, err := m.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestJWT_Garbage(t *testing.T) {
	m := newTestManager(t, time.Hour)
	for _, tok := range []string{"", "abc", "a.b.c"} {
		if _, err := m.Parse(tok); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("Parse(%q): expected ErrInvalidToken, got %v", tok, err)
		}
	}
}
