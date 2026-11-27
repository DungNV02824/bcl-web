package middleware_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"bcl-web/backend/internal/auth"
	"bcl-web/backend/internal/middleware"
	"bcl-web/backend/internal/models"
	"bcl-web/backend/internal/utils"
)

const testSecret = "middleware-test-secret"

type errorEnvelope struct {
	Success bool `json:"success"`
	Error   struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func init() {
	gin.SetMode(gin.TestMode)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newRouter dựng router tối giản với middleware giống production.
func newRouter(t *testing.T, tokens auth.TokenManager) *gin.Engine {
	t.Helper()
	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Recovery(discardLogger()),
		middleware.CORS([]string{"http://localhost:5173"}),
	)

	r.GET("/panic", func(*gin.Context) { panic("boom") })
	r.GET("/public", func(c *gin.Context) { utils.OK(c, "ok") })

	protected := r.Group("/p", middleware.Auth(tokens))
	protected.GET("/me", func(c *gin.Context) {
		id, _ := middleware.CurrentUserID(c)
		utils.OK(c, gin.H{
			"id":    id,
			"email": middleware.CurrentUserEmail(c),
			"role":  middleware.CurrentUserRole(c),
		})
	})
	protected.GET("/admin", middleware.RequireRole(models.RoleAdmin), func(c *gin.Context) {
		utils.OK(c, "admin")
	})

	// RequireRole khi thiếu Auth phía trước -> 401.
	r.GET("/no-auth-admin", middleware.RequireRole(models.RoleAdmin), func(c *gin.Context) {
		utils.OK(c, "unreachable")
	})
	return r
}

func newTokens(t *testing.T, ttl time.Duration) *auth.JWTManager {
	t.Helper()
	m, err := auth.NewJWTManager(testSecret, ttl)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func serve(r http.Handler, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func expectErrorEnvelope(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", w.Code, status, w.Body.String())
	}
	var env errorEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("body is not a JSON envelope: %q", w.Body.String())
	}
	if env.Success || env.Error.Code != code || env.Error.Message == "" {
		t.Fatalf("unexpected envelope: %s", w.Body.String())
	}
}

func TestAuth(t *testing.T) {
	tokens := newTokens(t, time.Hour)
	r := newRouter(t, tokens)

	valid, _, err := tokens.Generate(42, "a@b.c", models.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	otherSecret, err := auth.NewJWTManager("another-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	forged, _, _ := otherSecret.Generate(42, "a@b.c", models.RoleAdmin)

	for name, header := range map[string]string{
		"missing header": "",
		"wrong scheme":   "Basic " + valid,
		"empty bearer":   "Bearer ",
		"garbage token":  "Bearer not-a-jwt",
		"wrong secret":   "Bearer " + forged,
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/p/me", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			expectErrorEnvelope(t, serve(r, req), http.StatusUnauthorized, utils.CodeUnauthorized)
		})
	}

	t.Run("valid token sets context", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/p/me", nil)
		req.Header.Set("Authorization", "bearer "+valid) // scheme không phân biệt hoa thường
		w := serve(r, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", w.Code, w.Body.String())
		}
		var env struct {
			Data struct {
				ID    int64  `json:"id"`
				Email string `json:"email"`
				Role  string `json:"role"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &env)
		if env.Data.ID != 42 || env.Data.Email != "a@b.c" || env.Data.Role != models.RoleUser {
			t.Errorf("context = %+v", env.Data)
		}
	})
}

func TestAuth_ExpiredToken(t *testing.T) {
	// Tự ký một token cùng secret nhưng đã hết hạn 1 giờ trước.
	past := time.Now().Add(-2 * time.Hour)
	claims := auth.Claims{
		Email: "a@b.c",
		Role:  models.RoleUser,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			IssuedAt:  jwt.NewNumericDate(past),
			ExpiresAt: jwt.NewNumericDate(past.Add(time.Hour)),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	r := newRouter(t, newTokens(t, time.Hour))
	req := httptest.NewRequest(http.MethodGet, "/p/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	expectErrorEnvelope(t, serve(r, req), http.StatusUnauthorized, utils.CodeUnauthorized)
}

func TestRequireRole(t *testing.T) {
	tokens := newTokens(t, time.Hour)
	r := newRouter(t, tokens)

	userTok, _, _ := tokens.Generate(1, "u@b.c", models.RoleUser)
	adminTok, _, _ := tokens.Generate(2, "a@b.c", models.RoleAdmin)

	t.Run("user forbidden", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/p/admin", nil)
		req.Header.Set("Authorization", "Bearer "+userTok)
		expectErrorEnvelope(t, serve(r, req), http.StatusForbidden, utils.CodeForbidden)
	})

	t.Run("admin allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/p/admin", nil)
		req.Header.Set("Authorization", "Bearer "+adminTok)
		if w := serve(r, req); w.Code != http.StatusOK {
			t.Fatalf("status = %d body %s", w.Code, w.Body.String())
		}
	})

	t.Run("without auth middleware", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/no-auth-admin", nil)
		expectErrorEnvelope(t, serve(r, req), http.StatusUnauthorized, utils.CodeUnauthorized)
	})
}

func TestRecovery_ReturnsEnvelope(t *testing.T) {
	r := newRouter(t, newTokens(t, time.Hour))
	w := serve(r, httptest.NewRequest(http.MethodGet, "/panic", nil))
	expectErrorEnvelope(t, w, http.StatusInternalServerError, utils.CodeInternal)
}

func TestRequestID(t *testing.T) {
	r := newRouter(t, newTokens(t, time.Hour))

	t.Run("generated when missing", func(t *testing.T) {
		w := serve(r, httptest.NewRequest(http.MethodGet, "/public", nil))
		if len(w.Header().Get(middleware.HeaderRequestID)) != 32 {
			t.Errorf("X-Request-ID = %q", w.Header().Get(middleware.HeaderRequestID))
		}
	})

	t.Run("propagated when valid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/public", nil)
		req.Header.Set(middleware.HeaderRequestID, "abc-123")
		if got := serve(r, req).Header().Get(middleware.HeaderRequestID); got != "abc-123" {
			t.Errorf("X-Request-ID = %q", got)
		}
	})

	t.Run("replaced when unsafe", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/public", nil)
		req.Header.Set(middleware.HeaderRequestID, "bad id\nwith newline")
		if got := serve(r, req).Header().Get(middleware.HeaderRequestID); got == "bad id\nwith newline" || got == "" {
			t.Errorf("X-Request-ID = %q", got)
		}
	})
}

func TestCORS(t *testing.T) {
	r := newRouter(t, newTokens(t, time.Hour))

	t.Run("allowed simple request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/public", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		w := serve(r, req)
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
			t.Errorf("Allow-Origin = %q", got)
		}
		if w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Error("Allow-Credentials must not be sent (Bearer token, no cookies)")
		}
	})

	t.Run("disallowed preflight", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/public", nil)
		req.Header.Set("Origin", "http://evil.example")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		w := serve(r, req)
		expectErrorEnvelope(t, w, http.StatusForbidden, utils.CodeForbidden)
		if w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Error("disallowed origin must not receive CORS headers")
		}
	})

	t.Run("disallowed simple request passes without CORS headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/public", nil)
		req.Header.Set("Origin", "http://evil.example")
		w := serve(r, req)
		if w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("status = %d, Allow-Origin = %q", w.Code, w.Header().Get("Access-Control-Allow-Origin"))
		}
	})
}
