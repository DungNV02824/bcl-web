package validators

import (
	"errors"
	"testing"

	"github.com/gin-gonic/gin/binding"
)

type sample struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required,notblank"`
}

func TestTranslate(t *testing.T) {
	Register()
	Register() // gọi lần hai không được panic

	err := binding.Validator.ValidateStruct(&sample{Email: "bad", Password: "123", FullName: "   "})
	if err == nil {
		t.Fatal("expected validation error")
	}

	details := Translate(err)
	want := map[string]string{
		"email":     "Email không hợp lệ",
		"password":  "Tối thiểu 8 ký tự",
		"full_name": "Trường này là bắt buộc",
	}
	for k, v := range want {
		if details[k] != v {
			t.Errorf("details[%q] = %q, want %q", k, details[k], v)
		}
	}
}

func TestTranslate_NonValidationError(t *testing.T) {
	if got := Translate(errors.New("boom")); got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}
