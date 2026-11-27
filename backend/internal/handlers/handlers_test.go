package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/handlers"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/repositories"
	"bcl-web/backend/internal/routes"
	"bcl-web/backend/internal/services"
	"bcl-web/backend/internal/validators"
)

// ---------------------------------------------------------------------------
// Fake repository (in-memory) thay cho PostgreSQL.
// ---------------------------------------------------------------------------

type fakeUserRepo struct {
	mu     sync.Mutex
	nextID int64
	users  map[int64]models.User
}

var _ repositories.UserRepository = (*fakeUserRepo)(nil)

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{nextID: 1, users: map[int64]models.User{}}
}

func (r *fakeUserRepo) Create(_ context.Context, u *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return repositories.ErrConflict
		}
	}
	now := time.Now().UTC()
	u.ID, u.CreatedAt, u.UpdatedAt = r.nextID, now, now
	r.nextID++
	r.users[u.ID] = *u
	return nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id int64) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return nil, repositories.ErrNotFound
	}
	return &u, nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == email {
			return &u, nil
		}
	}
	return nil, repositories.ErrNotFound
}

func (r *fakeUserRepo) List(_ context.Context, limit, offset int) ([]models.User, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	all := make([]models.User, 0, len(r.users))
	for _, u := range r.users {
		all = append(all, u)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := int64(len(all))
	if offset >= len(all) {
		return []models.User{}, total, nil
	}
	end := min(offset+limit, len(all))
	return all[offset:end], total, nil
}

// seed thêm user trực tiếp vào repo (mật khẩu được băm thật).
func (r *fakeUserRepo) seed(t *testing.T, email, password, role string) models.User {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	u := &models.User{Email: email, PasswordHash: hash, FullName: "Seed " + role, Role: role}
	if err := r.Create(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	return *u
}

type failingPinger struct{}

func (failingPinger) Ping(context.Context) error { return errors.New("connection refused") }

type okPinger struct{}

func (okPinger) Ping(context.Context) error { return nil }

// ---------------------------------------------------------------------------
// Test harness
// ---------------------------------------------------------------------------

type testApp struct {
	router *gin.Engine
	repo   *fakeUserRepo
	tokens *auth.JWTManager
}

func newTestApp(t *testing.T, pinger handlers.Pinger) *testApp {
	t.Helper()
	gin.SetMode(gin.TestMode)
	validators.Register()

	repo := newFakeUserRepo()
	tokens, err := auth.NewJWTManager("test-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	router := routes.NewRouter(routes.Deps{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		Tokens:         tokens,
		AllowedOrigins: []string{"http://localhost:5173"},
		Health:         handlers.NewHealthHandler(pinger, "test"),
		Auth:           handlers.NewAuthHandler(services.NewAuthService(repo, tokens)),
		Users:          handlers.NewUserHandler(services.NewUserService(repo)),
	})
	return &testApp{router: router, repo: repo, tokens: tokens}
}

type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Meta    *struct {
		Page     int   `json:"page"`
		PageSize int   `json:"page_size"`
		Total    int64 `json:"total"`
	} `json:"meta"`
	Error *struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Details map[string]string `json:"details"`
	} `json:"error"`
}

func (a *testApp) do(t *testing.T, method, path, token string, body any) (*httptest.ResponseRecorder, envelope) {
	t.Helper()
	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)

	var env envelope
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
			t.Fatalf("response is not a JSON envelope: %q", w.Body.String())
		}
	}
	return w, env
}

func (a *testApp) tokenFor(t *testing.T, u models.User) string {
	t.Helper()
	tok, _, err := a.tokens.Generate(u.ID, u.Email, u.Role)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func expectError(t *testing.T, w *httptest.ResponseRecorder, env envelope, status int, code string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", w.Code, status, w.Body.String())
	}
	if env.Success || env.Error == nil || env.Error.Code != code {
		t.Fatalf("unexpected error envelope: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestHealth(t *testing.T) {
	for name, tc := range map[string]struct {
		pinger handlers.Pinger
		db     string
	}{
		"db ok":   {okPinger{}, "ok"},
		"db down": {failingPinger{}, "down"},
	} {
		t.Run(name, func(t *testing.T) {
			app := newTestApp(t, tc.pinger)
			w, env := app.do(t, http.MethodGet, "/api/v1/health", "", nil)
			if w.Code != http.StatusOK || !env.Success {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
			}
			var data handlers.HealthResponse
			_ = json.Unmarshal(env.Data, &data)
			if data.Status != "ok" || data.DB != tc.db || data.Version != "test" {
				t.Errorf("data = %+v", data)
			}
			if w.Header().Get("X-Request-ID") == "" {
				t.Error("X-Request-ID header missing")
			}
		})
	}
}

func TestRegister_Success(t *testing.T) {
	app := newTestApp(t, okPinger{})

	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"email": "  New.User@Example.com ", "password": "Secret@123", "full_name": "Nguyễn Văn A",
	})
	if w.Code != http.StatusCreated || !env.Success {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Error("response must never contain password fields")
	}

	var data models.AuthResponse
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.User.Email != "new.user@example.com" || data.User.Role != models.RoleUser || data.User.FullName != "Nguyễn Văn A" {
		t.Errorf("user = %+v", data.User)
	}
	if data.AccessToken == "" || data.ExpiresIn != 3600 {
		t.Errorf("token = %q expires_in = %d", data.AccessToken, data.ExpiresIn)
	}
	if _, err := app.tokens.Parse(data.AccessToken); err != nil {
		t.Errorf("returned token is invalid: %v", err)
	}
}

func TestRegister_ValidationError(t *testing.T) {
	app := newTestApp(t, okPinger{})
	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"email": "not-an-email", "password": "short", "full_name": " ",
	})
	expectError(t, w, env, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	for _, f := range []string{"email", "password", "full_name"} {
		if env.Error.Details[f] == "" {
			t.Errorf("missing details for %s: %v", f, env.Error.Details)
		}
	}
}

func TestRegister_MalformedJSON(t *testing.T) {
	app := newTestApp(t, okPinger{})
	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", `{"email":`)
	expectError(t, w, env, http.StatusBadRequest, "BAD_REQUEST")
}

func TestRegister_EmptyBody(t *testing.T) {
	app := newTestApp(t, okPinger{})
	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", nil)
	expectError(t, w, env, http.StatusBadRequest, "BAD_REQUEST")
}

func TestRegister_MissingFields(t *testing.T) {
	app := newTestApp(t, okPinger{})
	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{})
	expectError(t, w, env, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	for _, f := range []string{"email", "password", "full_name"} {
		if env.Error.Details[f] == "" {
			t.Errorf("missing details for %s: %v", f, env.Error.Details)
		}
	}
}

func TestRegister_PasswordTooLong(t *testing.T) {
	app := newTestApp(t, okPinger{})
	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"email": "long@example.com", "password": strings.Repeat("a", 73), "full_name": "Long",
	})
	expectError(t, w, env, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	if env.Error.Details["password"] == "" {
		t.Errorf("details = %v", env.Error.Details)
	}
}

func TestRegister_Conflict(t *testing.T) {
	app := newTestApp(t, okPinger{})
	app.repo.seed(t, "dup@example.com", "Secret@123", models.RoleUser)

	w, env := app.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"email": "DUP@example.com", "password": "Secret@123", "full_name": "Dup",
	})
	expectError(t, w, env, http.StatusConflict, "CONFLICT")
}

func TestLogin(t *testing.T) {
	app := newTestApp(t, okPinger{})
	app.repo.seed(t, "user@example.com", "Secret@123", models.RoleUser)

	t.Run("success", func(t *testing.T) {
		w, env := app.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email": "USER@example.com", "password": "Secret@123",
		})
		if w.Code != http.StatusOK || !env.Success {
			t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
		}
		var data models.AuthResponse
		_ = json.Unmarshal(env.Data, &data)
		if data.User.Email != "user@example.com" || data.AccessToken == "" {
			t.Errorf("data = %+v", data)
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		w, env := app.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email": "user@example.com", "password": "Wrong@123",
		})
		expectError(t, w, env, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("unknown email", func(t *testing.T) {
		w, env := app.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email": "nobody@example.com", "password": "Secret@123",
		})
		expectError(t, w, env, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("validation error", func(t *testing.T) {
		w, env := app.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email": "not-an-email",
		})
		expectError(t, w, env, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
		if env.Error.Details["email"] == "" || env.Error.Details["password"] == "" {
			t.Errorf("details = %v", env.Error.Details)
		}
	})

	t.Run("expires_in in seconds and token claims", func(t *testing.T) {
		w, env := app.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email": "user@example.com", "password": "Secret@123",
		})
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d", w.Code)
		}
		var data models.AuthResponse
		_ = json.Unmarshal(env.Data, &data)
		if data.ExpiresIn != int64(time.Hour/time.Second) {
			t.Errorf("expires_in = %d", data.ExpiresIn)
		}
		claims, err := app.tokens.Parse(data.AccessToken)
		if err != nil {
			t.Fatal(err)
		}
		if claims.Subject != fmt.Sprint(data.User.ID) || claims.Email != "user@example.com" ||
			claims.Role != models.RoleUser || claims.IssuedAt == nil || claims.ExpiresAt == nil {
			t.Errorf("claims = %+v", claims)
		}
	})
}

func TestMe(t *testing.T) {
	app := newTestApp(t, okPinger{})
	u := app.repo.seed(t, "me@example.com", "Secret@123", models.RoleUser)

	t.Run("no token", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/auth/me", "", nil)
		expectError(t, w, env, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("invalid token", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/auth/me", "garbage", nil)
		expectError(t, w, env, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("valid token", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/auth/me", app.tokenFor(t, u), nil)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", w.Code, w.Body.String())
		}
		var data map[string]any
		_ = json.Unmarshal(env.Data, &data)
		if data["email"] != "me@example.com" || data["id"] != float64(u.ID) {
			t.Errorf("data = %v", data)
		}
		for _, key := range []string{"id", "email", "full_name", "role", "created_at", "updated_at"} {
			if _, ok := data[key]; !ok {
				t.Errorf("missing key %q", key)
			}
		}
		if _, ok := data["password_hash"]; ok {
			t.Error("password_hash must not be exposed")
		}
	})
}

func TestUsersList(t *testing.T) {
	app := newTestApp(t, okPinger{})
	admin := app.repo.seed(t, "admin@example.com", "Admin@123", models.RoleAdmin)
	user := app.repo.seed(t, "user@example.com", "Secret@123", models.RoleUser)
	for i := range 3 {
		app.repo.seed(t, fmt.Sprintf("u%d@example.com", i), "Secret@123", models.RoleUser)
	}

	t.Run("forbidden for normal user", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/users", app.tokenFor(t, user), nil)
		expectError(t, w, env, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("unauthorized without token", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/users", "", nil)
		expectError(t, w, env, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("admin with pagination", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/users?page=2&page_size=2", app.tokenFor(t, admin), nil)
		if w.Code != http.StatusOK || !env.Success {
			t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
		}
		var data []models.UserResponse
		_ = json.Unmarshal(env.Data, &data)
		if len(data) != 2 {
			t.Errorf("len(data) = %d", len(data))
		}
		if env.Meta == nil || env.Meta.Page != 2 || env.Meta.PageSize != 2 || env.Meta.Total != 5 {
			t.Errorf("meta = %+v", env.Meta)
		}
	})

	t.Run("page beyond range returns empty array", func(t *testing.T) {
		w, env := app.do(t, http.MethodGet, "/api/v1/users?page=99", app.tokenFor(t, admin), nil)
		if w.Code != http.StatusOK || string(env.Data) != "[]" {
			t.Errorf("unexpected response: %d %s", w.Code, w.Body.String())
		}
	})
}

func TestUsersGetByID(t *testing.T) {
	app := newTestApp(t, okPinger{})
	admin := app.repo.seed(t, "admin@example.com", "Admin@123", models.RoleAdmin)
	user := app.repo.seed(t, "user@example.com", "Secret@123", models.RoleUser)
	other := app.repo.seed(t, "other@example.com", "Secret@123", models.RoleUser)

	cases := []struct {
		name   string
		actor  models.User
		path   string
		status int
		code   string
	}{
		{"admin views other", admin, fmt.Sprintf("/api/v1/users/%d", other.ID), http.StatusOK, ""},
		{"user views self", user, fmt.Sprintf("/api/v1/users/%d", user.ID), http.StatusOK, ""},
		{"user views other", user, fmt.Sprintf("/api/v1/users/%d", other.ID), http.StatusForbidden, "FORBIDDEN"},
		{"not found", admin, "/api/v1/users/9999", http.StatusNotFound, "NOT_FOUND"},
		{"invalid id", admin, "/api/v1/users/abc", http.StatusBadRequest, "BAD_REQUEST"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, env := app.do(t, http.MethodGet, tc.path, app.tokenFor(t, tc.actor), nil)
			if tc.code != "" {
				expectError(t, w, env, tc.status, tc.code)
				return
			}
			if w.Code != tc.status || !env.Success {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestNotFoundRoute(t *testing.T) {
	app := newTestApp(t, okPinger{})
	w, env := app.do(t, http.MethodGet, "/api/v1/does-not-exist", "", nil)
	expectError(t, w, env, http.StatusNotFound, "NOT_FOUND")
}

func TestCORSPreflight(t *testing.T) {
	app := newTestApp(t, okPinger{})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()
	app.router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("Allow-Origin = %q", got)
	}

	req = httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "http://evil.example")
	w = httptest.NewRecorder()
	app.router.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"FORBIDDEN"`) {
		t.Errorf("disallowed preflight: status = %d body %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("disallowed origin must not receive CORS headers")
	}
}
