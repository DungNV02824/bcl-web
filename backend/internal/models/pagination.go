package models

// Giá trị mặc định và giới hạn phân trang.
const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// PaginationParams là tham số phân trang đã được chuẩn hoá từ query string.
type PaginationParams struct {
	Page     int
	PageSize int
}

// Offset trả về vị trí bắt đầu cho câu SQL OFFSET.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// Limit trả về số bản ghi tối đa cho câu SQL LIMIT.
func (p PaginationParams) Limit() int {
	return p.PageSize
}

// PaginationMeta là trường "meta" trong response envelope của API danh sách.
type PaginationMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// NewPaginationMeta tạo meta từ tham số và tổng số bản ghi.
func NewPaginationMeta(p PaginationParams, total int64) PaginationMeta {
	return PaginationMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
}
