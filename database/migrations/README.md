# database/migrations

> **Nguồn chuẩn (source of truth) của schema là [`backend/migrations/`](../../backend/migrations)**,
> không phải thư mục này.

## Vì sao có hai thư mục migrations?

| Thư mục                | Vai trò                                                                                         |
| ---------------------- | ----------------------------------------------------------------------------------------------- |
| `backend/migrations/`  | Migration của ứng dụng (định dạng golang-migrate), được **embed** vào binary backend qua `embed.go` và tự chạy khi khởi động nếu `AUTO_MIGRATE=true`. |
| `database/migrations/` | Chỉ dành cho script do DBA quản lý tập trung hoặc script bổ sung **ngoài vòng đời ứng dụng** (tạo role/user DB, phân quyền, extension cấp cluster, tuning, script chuyển đổi dữ liệu một lần...). |

## Quy tắc

1. Mọi thay đổi schema mà code backend phụ thuộc (bảng, cột, index, constraint) **phải** viết
   trong `backend/migrations/` theo cặp:
   ```
   NNNNNN_mo_ta.up.sql
   NNNNNN_mo_ta.down.sql
   ```
   ví dụ `000002_create_products_table.up.sql`.
2. Không sửa migration đã được áp dụng lên môi trường dùng chung — luôn tạo migration mới.
3. Script đặt ở thư mục này phải ghi rõ ở đầu file: mục đích, người chịu trách nhiệm,
   môi trường áp dụng, có idempotent hay không.
4. Không đặt dữ liệu mẫu ở đây — dữ liệu mẫu nằm trong [`../seeds/`](../seeds).

## Chạy migration thủ công (tuỳ chọn)

Backend tự migrate khi khởi động. Nếu muốn chạy tay, dùng
[migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate):

```bash
migrate -path backend/migrations \
  -database "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" up

# Rollback 1 bước
migrate -path backend/migrations \
  -database "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" down 1
```

Hoặc dùng target trong `backend/Makefile`: `make migrate-up`, `make migrate-down`.
