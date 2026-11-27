// Package utils chứa các helper dùng chung cho tầng HTTP:
// response envelope, AppError và phân trang.
package utils

import (
	"net/http"
)

// Mã lỗi chuẩn trong response envelope (xem docs/api.md).
const (
	CodeValidation   = "VALIDATION_ERROR"
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
	CodeNotFound     = "NOT_FOUND"
	CodeConflict     = "CONFLICT"
	CodeInternal     = "INTERNAL_ERROR"
	CodeBadRequest   = "BAD_REQUEST"
)

// AppError là lỗi nghiệp vụ mang theo mã lỗi, HTTP status và thông điệp an toàn
// để trả về cho client. Err (nếu có) là lỗi gốc, chỉ dùng để ghi log.
type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
	Details    any
	Err        error
}

// Error cài đặt interface error.
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

// Unwrap cho phép errors.Is / errors.As đi tới lỗi gốc.
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithDetails trả về bản sao của lỗi kèm details.
func (e *AppError) WithDetails(details any) *AppError {
	cp := *e
	cp.Details = details
	return &cp
}

// WithErr trả về bản sao của lỗi kèm lỗi gốc (để log).
func (e *AppError) WithErr(err error) *AppError {
	cp := *e
	cp.Err = err
	return &cp
}

// NewAppError tạo AppError tuỳ ý.
func NewAppError(status int, code, message string) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status}
}

// ErrBadRequest — 400, request sai định dạng.
func ErrBadRequest(message string) *AppError {
	return NewAppError(http.StatusBadRequest, CodeBadRequest, message)
}

// ErrValidation — 422, dữ liệu không hợp lệ; details là map field -> thông điệp.
func ErrValidation(details any) *AppError {
	return &AppError{
		Code:       CodeValidation,
		Message:    "Dữ liệu không hợp lệ",
		HTTPStatus: http.StatusUnprocessableEntity,
		Details:    details,
	}
}

// ErrUnauthorized — 401, chưa xác thực hoặc token không hợp lệ.
func ErrUnauthorized(message string) *AppError {
	return NewAppError(http.StatusUnauthorized, CodeUnauthorized, message)
}

// ErrForbidden — 403, không đủ quyền.
func ErrForbidden(message string) *AppError {
	return NewAppError(http.StatusForbidden, CodeForbidden, message)
}

// ErrNotFound — 404, không tìm thấy tài nguyên.
func ErrNotFound(message string) *AppError {
	return NewAppError(http.StatusNotFound, CodeNotFound, message)
}

// ErrConflict — 409, xung đột dữ liệu (ví dụ email đã tồn tại).
func ErrConflict(message string) *AppError {
	return NewAppError(http.StatusConflict, CodeConflict, message)
}

// ErrInternal — 500, lỗi hệ thống. Thông điệp trả về client luôn chung chung,
// lỗi gốc chỉ được ghi log.
func ErrInternal(err error) *AppError {
	return &AppError{
		Code:       CodeInternal,
		Message:    "Đã có lỗi xảy ra, vui lòng thử lại sau",
		HTTPStatus: http.StatusInternalServerError,
		Err:        err,
	}
}
