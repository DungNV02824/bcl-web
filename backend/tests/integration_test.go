//go:build integration

// Package tests chứa integration test chạy trên PostgreSQL thật.
//
// Chạy:
//
//	TEST_DATABASE_URL="postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" \
//	  go test -tags integration -count=1 ./tests/...
//
// Nếu TEST_DATABASE_URL không được đặt, test sẽ được skip.
// Test chỉ tạo/xoá các user có email dạng it-*@integration.test.
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/handlers"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/repositories"
	"bcl-web/backend/internal/routes"
	"bcl-web/backend/internal/services"
	"bcl-web/backend/internal/validators"
	"bcl-web/backend/migrations"
	"bcl-web/backend/pkg/database"
)

const emailPattern = "it-%%@integration.test"

type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Meta    *struct {
		Page     int   `json:"page"`
		PageSize int   `json:"page_size"`
		Total    int64 `json:"total"`
	} `json:"meta"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type harness struct {
	pool   *pgxpool.Pool
	router *gin.Engine
}

func setup(t *testing.T) *harness {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping integration tests")
	}

	gin.SetMode(gin.TestMode)
	validators.Register()

	if _, err := database.Migrate(migrations.FS, dsn); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := database.NewPool(ctx, database.Config{DSN: dsn, MaxConns: 4, ConnectRetries: 3}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	cleanup := func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email LIKE $1`, emailPattern)
	}
	cleanup()
	t.Cleanup(func() {
		cleanup()
		pool.Close()
	})

	tokens, err := auth.NewJWTManager("integration-test-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	repo := repositories.NewUserRepository(pool)

	router := routes.NewRouter(routes.Deps{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		Tokens:         tokens,
		AllowedOrigins: []string{"http://localhost:5173"},
		Health:         handlers.NewHealthHandler(pool, "integration"),
		Auth:           handlers.NewAuthHandler(services.NewAuthService(repo, tokens)),
		Users:          handlers.NewUserHandler(services.NewUserService(repo)),
	})
	return &harness{pool: pool, router: router}
}

func (h *harness) do(t *testing.T, method, path, token string, body any) (int, envelope) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, req)

	var env envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid envelope: %s", w.Body.String())
	}
	return w.Code, env
}

func TestIntegration_AuthAndUsersFlow(t *testing.T) {
	h := setup(t)
	email := fmt.Sprintf("it-%d@integration.test", time.Now().UnixNano())

	// Health
	status, env := h.do(t, http.MethodGet, "/api/v1/health", "", nil)
	if status != http.StatusOK || !bytes.Contains(env.Data, []byte(`"db":"ok"`)) {
		t.Fatalf("health: %d %s", status, env.Data)
	}

	// Register
	status, env = h.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"email": email, "password": "Secret@123", "full_name": "Integration User",
	})
	if status != http.StatusCreated {
		t.Fatalf("register: %d %+v", status, env.Error)
	}
	var reg models.AuthResponse
	_ = json.Unmarshal(env.Data, &reg)

	// Duplicate register -> 409
	status, env = h.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"email": email, "password": "Secret@123", "full_name": "Dup",
	})
	if status != http.StatusConflict || env.Error == nil || env.Error.Code != "CONFLICT" {
		t.Fatalf("duplicate register: %d %+v", status, env.Error)
	}

	// Login
	status, env = h.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": email, "password": "Secret@123",
	})
	if status != http.StatusOK {
		t.Fatalf("login: %d %+v", status, env.Error)
	}
	var login models.AuthResponse
	_ = json.Unmarshal(env.Data, &login)

	// Me
	status, env = h.do(t, http.MethodGet, "/api/v1/auth/me", login.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("me: %d %+v", status, env.Error)
	}
	var me models.UserResponse
	_ = json.Unmarshal(env.Data, &me)
	if me.ID != reg.User.ID || me.Email != email {
		t.Fatalf("me mismatch: %+v vs %+v", me, reg.User)
	}

	// List as normal user -> 403
	status, _ = h.do(t, http.MethodGet, "/api/v1/users", login.AccessToken, nil)
	if status != http.StatusForbidden {
		t.Fatalf("list as user: %d", status)
	}

	// Promote to admin, log in again, list -> 200
	if _, err := h.pool.Exec(context.Background(), `UPDATE users SET role = 'admin' WHERE id = $1`, me.ID); err != nil {
		t.Fatal(err)
	}
	_, env = h.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": email, "password": "Secret@123",
	})
	var adminLogin models.AuthResponse
	_ = json.Unmarshal(env.Data, &adminLogin)

	status, env = h.do(t, http.MethodGet, "/api/v1/users?page=1&page_size=5", adminLogin.AccessToken, nil)
	if status != http.StatusOK || env.Meta == nil || env.Meta.Total < 1 || env.Meta.PageSize != 5 {
		t.Fatalf("list as admin: %d meta=%+v err=%+v", status, env.Meta, env.Error)
	}

	// Get by id
	status, _ = h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/users/%d", me.ID), adminLogin.AccessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("get by id: %d", status)
	}
	status, env = h.do(t, http.MethodGet, "/api/v1/users/999999999", adminLogin.AccessToken, nil)
	if status != http.StatusNotFound || env.Error == nil || env.Error.Code != "NOT_FOUND" {
		t.Fatalf("get missing: %d %+v", status, env.Error)
	}
}
