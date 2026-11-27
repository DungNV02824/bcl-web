package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/models"
)

// SuccessResponse là envelope cho response thành công.
type SuccessResponse struct {
	Success bool                   `json:"success"`
	Data    any                    `json:"data"`
	Meta    *models.PaginationMeta `json:"meta,omitempty"`
}

// ErrorBody là nội dung trường "error" trong envelope lỗi.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrorResponse là envelope cho response lỗi.
type ErrorResponse struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

// OK trả về 200 với data.
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, SuccessResponse{Success: true, Data: data})
}

// Created trả về 201 với data.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, SuccessResponse{Success: true, Data: data})
}

// Paginated trả về 200 với data dạng danh sách kèm meta phân trang.
func Paginated(c *gin.Context, data any, meta models.PaginationMeta) {
	c.JSON(http.StatusOK, SuccessResponse{Success: true, Data: data, Meta: &meta})
}

// Error ghi response lỗi theo envelope và abort chuỗi handler.
// Lỗi không phải *AppError được coi là lỗi nội bộ (500) và không lộ chi tiết ra client.
// Lỗi gốc được gắn vào gin.Context để middleware Logger ghi lại.
func Error(c *gin.Context, err error) {
	if err == nil {
		err = errors.New("utils.Error called with nil error")
	}

	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = ErrInternal(err)
	}

	_ = c.Error(err)

	c.AbortWithStatusJSON(appErr.HTTPStatus, ErrorResponse{
		Success: false,
		Error: ErrorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}
