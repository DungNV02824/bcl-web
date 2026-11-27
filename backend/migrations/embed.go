// Package migrations nhúng các file migration SQL (định dạng golang-migrate)
// vào binary để backend có thể tự chạy migration khi khởi động.
//
// Quy ước đặt tên: {version}_{mô_tả}.up.sql / {version}_{mô_tả}.down.sql,
// ví dụ 000002_create_orders_table.up.sql.
package migrations

import "embed"

// FS chứa toàn bộ file *.sql trong thư mục này.
//
//go:embed *.sql
var FS embed.FS
