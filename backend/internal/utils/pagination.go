package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"bcl-web/backend/internal/models"
)

// ParsePagination đọc query ?page=&page_size= và chuẩn hoá:
//   - giá trị thiếu, không phải số hoặc < 1 -> dùng mặc định;
//   - page_size > MaxPageSize -> giới hạn về MaxPageSize.
func ParsePagination(c *gin.Context) models.PaginationParams {
	page := parsePositiveInt(c.Query("page"), models.DefaultPage)
	pageSize := parsePositiveInt(c.Query("page_size"), models.DefaultPageSize)
	if pageSize > models.MaxPageSize {
		pageSize = models.MaxPageSize
	}
	return models.PaginationParams{Page: page, PageSize: pageSize}
}

func parsePositiveInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 {
		return fallback
	}
	return v
}

// ParseIDParam đọc path param kiểu số nguyên dương (ví dụ :id).
func ParseIDParam(c *gin.Context, name string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id < 1 {
		return 0, ErrBadRequest("Tham số " + name + " không hợp lệ")
	}
	return id, nil
}
