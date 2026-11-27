package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/models"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newContext() (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return c, w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", w.Body.String(), err)
	}
	return body
}

func TestOK(t *testing.T) {
	c, w := newContext()
	OK(c, map[string]string{"hello": "world"})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := decode(t, w)
	if body["success"] != true {
		t.Errorf("success = %v", body["success"])
	}
	if data := body["data"].(map[string]any); data["hello"] != "world" {
		t.Errorf("data = %v", data)
	}
	if _, ok := body["meta"]; ok {
		t.Error("meta must be omitted")
	}
	if _, ok := body["error"]; ok {
		t.Error("error must be omitted")
	}
}

func TestOK_NilDataStillPresent(t *testing.T) {
	c, w := newContext()
	OK(c, nil)
	if body := decode(t, w); !hasKey(body, "data") {
		t.Errorf("data key must be present: %v", body)
	}
}

func TestCreated(t *testing.T) {
	c, w := newContext()
	Created(c, 1)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestPaginated(t *testing.T) {
	c, w := newContext()
	Paginated(c, []int{1, 2}, models.PaginationMeta{Page: 2, PageSize: 2, Total: 5})

	body := decode(t, w)
	meta := body["meta"].(map[string]any)
	if meta["page"] != float64(2) || meta["page_size"] != float64(2) || meta["total"] != float64(5) {
		t.Errorf("meta = %v", meta)
	}
}

func TestError_AppError(t *testing.T) {
	c, w := newContext()
	Error(c, ErrValidation(map[string]string{"email": "invalid"}))

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", w.Code)
	}
	if !c.IsAborted() {
		t.Error("context must be aborted")
	}
	body := decode(t, w)
	if body["success"] != false {
		t.Errorf("success = %v", body["success"])
	}
	e := body["error"].(map[string]any)
	if e["code"] != CodeValidation {
		t.Errorf("code = %v", e["code"])
	}
	if e["details"].(map[string]any)["email"] != "invalid" {
		t.Errorf("details = %v", e["details"])
	}
	if hasKey(body, "data") {
		t.Error("data must be absent on error")
	}
}

func TestError_WrappedAppError(t *testing.T) {
	c, w := newContext()
	Error(c, fmt.Errorf("wrap: %w", ErrNotFound("missing")))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestError_UnknownErrorHidesDetails(t *testing.T) {
	c, w := newContext()
	Error(c, errors.New("pq: secret connection string leaked"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	e := decode(t, w)["error"].(map[string]any)
	if e["code"] != CodeInternal {
		t.Errorf("code = %v", e["code"])
	}
	if e["message"] == "pq: secret connection string leaked" {
		t.Error("internal error message must not be exposed")
	}
	if len(c.Errors) != 1 {
		t.Error("original error should be attached to context for logging")
	}
}

func TestParsePagination(t *testing.T) {
	cases := []struct {
		query      string
		page, size int
		wantOffset int
	}{
		{"", 1, 20, 0},
		{"page=3&page_size=10", 3, 10, 20},
		{"page=0&page_size=-5", 1, 20, 0},
		{"page=abc&page_size=1000", 1, models.MaxPageSize, 0},
	}
	for _, tc := range cases {
		c, _ := newContext()
		c.Request = httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
		p := ParsePagination(c)
		if p.Page != tc.page || p.PageSize != tc.size || p.Offset() != tc.wantOffset {
			t.Errorf("query %q: got %+v offset %d", tc.query, p, p.Offset())
		}
	}
}

func hasKey(m map[string]any, k string) bool {
	_, ok := m[k]
	return ok
}
