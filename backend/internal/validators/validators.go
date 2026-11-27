// Package validators đăng ký custom validator cho gin binding (go-playground/validator)
// và chuyển lỗi validate sang map field -> thông điệp tiếng Việt để trả về client.
package validators

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var registerOnce sync.Once

// Register đăng ký custom tag và cấu hình lấy tên field theo json tag.
// An toàn khi gọi nhiều lần (chỉ chạy một lần).
func Register() {
	registerOnce.Do(func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			panic("validators: gin binding engine is not *validator.Validate")
		}

		// Dùng tên trong json tag (ví dụ "full_name") làm tên field trong lỗi.
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			if name == "" {
				return f.Name
			}
			return name
		})

		mustRegister(v, "notblank", notBlank)
	})
}

func mustRegister(v *validator.Validate, tag string, fn validator.Func) {
	if err := v.RegisterValidation(tag, fn); err != nil {
		panic(fmt.Sprintf("validators: register %q: %v", tag, err))
	}
}

// notBlank: chuỗi không được rỗng sau khi bỏ khoảng trắng.
func notBlank(fl validator.FieldLevel) bool {
	field := fl.Field()
	if field.Kind() != reflect.String {
		return true
	}
	return strings.TrimSpace(field.String()) != ""
}

// Translate chuyển lỗi validate thành map field -> thông điệp.
// Trả về nil nếu err không phải validator.ValidationErrors.
func Translate(err error) map[string]string {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return nil
	}

	out := make(map[string]string, len(verrs))
	for _, fe := range verrs {
		field := fe.Field()
		if _, exists := out[field]; exists {
			continue
		}
		out[field] = message(fe)
	}
	return out
}

func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required", "notblank":
		return "Trường này là bắt buộc"
	case "email":
		return "Email không hợp lệ"
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Tối thiểu %s ký tự", fe.Param())
		}
		return fmt.Sprintf("Giá trị tối thiểu là %s", fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Tối đa %s ký tự", fe.Param())
		}
		return fmt.Sprintf("Giá trị tối đa là %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("Giá trị phải là một trong: %s", fe.Param())
	default:
		return "Giá trị không hợp lệ"
	}
}
