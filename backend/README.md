# bcl-web — Backend (Go)

REST API cho bcl-web, viết bằng Go + Gin + PostgreSQL (pgx). Cung cấp mẫu xác thực JWT
và quản lý người dùng làm nền cho các module nghiệp vụ sau này.

## Công nghệ

| Thành phần        | Thư viện                                              |
| ----------------- | ----------------------------------------------------- |
| HTTP framework    | [gin-gonic/gin](https://github.com/gin-gonic/gin)     |
| PostgreSQL driver | [jackc/pgx/v5](https://github.com/jackc/pgx) (pgxpool) |
| Migration         | [golang-migrate/migrate/v4](https://github.com/golang-migrate/migrate) (embed + iofs, driver pgx/v5) |
| JWT               | [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) (HS256) |
| Băm mật khẩu      | golang.org/x/crypto/bcrypt (cost 10)                  |
| Validate          | go-playground/validator (qua binding tag của Gin)     |
| Cấu hình          | biến môi trường + [joho/godotenv](https://github.com/joho/godotenv) |
| Log               | `log/slog` (text khi dev, JSON khi production)        |

Yêu cầu: **Go 1.26+** (đã thử với Go 1.27), PostgreSQL 16.

## Cấu trúc thư mục

```
backend/
├── cmd/server/          # main.go: nạp config, logger, DB, migration, router, graceful shutdown
├── internal/
│   ├── config/          # Đọc & validate cấu hình từ env (.env)
│   ├── server/          # Bọc http.Server (timeout, Start/Shutdown)
│   ├── middleware/      # RequestID, Logger, Recovery, CORS, Auth (JWT), RequireRole
│   ├── routes/          # Khởi tạo gin.Engine và khai báo route /api/v1
│   ├── handlers/        # HTTP handler: Health, Auth, User
│   ├── services/        # Logic nghiệp vụ (AuthService, UserService)
│   ├── repositories/    # Truy cập dữ liệu (interface + cài đặt PostgreSQL)
│   ├── models/          # Entity, DTO request/response, phân trang
│   ├── validators/      # Custom validator + dịch lỗi validate sang tiếng Việt
│   ├── auth/            # JWT manager, hash/kiểm tra mật khẩu
│   └── utils/           # Response envelope, AppError, parse phân trang
├── pkg/
│   ├── database/        # NewPool (pgxpool, có retry) + Migrate (golang-migrate)
│   └── logger/          # Khởi tạo slog
├── migrations/          # File SQL migration (nguồn chuẩn) + embed.go
├── docs/openapi.yaml    # Đặc tả OpenAPI 3.0
├── tests/               # Integration test (build tag "integration")
├── Makefile
├── .air.toml            # Cấu hình hot reload (tuỳ chọn)
├── .env.example
└── go.mod
```

Luồng xử lý một request: `middleware -> handler -> service -> repository -> PostgreSQL`.
Handler chỉ đọc input và ghi response; service chứa nghiệp vụ và trả về `*utils.AppError`;
repository trả về `ErrNotFound` / `ErrConflict` để service dịch sang mã lỗi API.

## Chạy nhanh (không dùng Docker cho backend)

```bash
# 1. Khởi động PostgreSQL (ví dụ chỉ bật service postgres trong docker compose ở thư mục gốc)
docker compose up -d postgres

# 2. Tạo file cấu hình
cd backend
cp .env.example .env

# 3. Chạy server (migration tự chạy khi AUTO_MIGRATE=true)
go run ./cmd/server
# hoặc: make run

# 4. Kiểm tra
curl http://localhost:8080/api/v1/health
```

Tài khoản admin mẫu được tạo bằng script seed ở thư mục gốc (`deploy/scripts/seed.sh` hoặc
`seed.ps1`): `admin@bcl.local` / `Admin@123`.

## Biến môi trường

| Biến                    | Mặc định                 | Mô tả |
| ----------------------- | ------------------------ | ----- |
| `APP_ENV`               | `development`            | `development` \| `staging` \| `production` \| `test` |
| `APP_NAME`              | `bcl-web`                | Tên ứng dụng (gắn vào log) |
| `APP_VERSION`           | `0.1.0`                  | Phiên bản, trả về ở `/health` |
| `HTTP_HOST`             | `0.0.0.0`                | Địa chỉ lắng nghe |
| `HTTP_PORT`             | `8080`                   | Cổng HTTP |
| `HTTP_READ_TIMEOUT`     | `15s`                    | Timeout đọc request |
| `HTTP_WRITE_TIMEOUT`    | `15s`                    | Timeout ghi response |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s`                    | Thời gian tối đa chờ request đang xử lý khi tắt |
| `DB_HOST`               | `localhost`              | Host PostgreSQL (`postgres` khi chạy trong docker compose) |
| `DB_PORT`               | `5432`                   | |
| `DB_USER`               | `bcl`                    | |
| `DB_PASSWORD`           | `bcl_secret`             | |
| `DB_NAME`               | `bcl_web`                | |
| `DB_SSLMODE`            | `disable`                | `disable` \| `require` \| `verify-full`... |
| `DB_MAX_CONNS`          | `10`                     | Số kết nối tối đa trong pool |
| `DB_MIN_CONNS`          | `2`                      | Số kết nối tối thiểu giữ sẵn |
| `AUTO_MIGRATE`          | `true`                   | Tự chạy migration khi khởi động |
| `JWT_SECRET`            | `change-me-in-production`| **Bắt buộc đổi** khi `APP_ENV=production` (≥ 32 ký tự), nếu không server từ chối khởi động |
| `JWT_EXPIRES_IN`        | `24h`                    | Thời gian sống của token (Go duration) |
| `CORS_ALLOWED_ORIGINS`  | `http://localhost:5173`  | Danh sách origin, cách nhau bởi dấu phẩy (`*` = mọi origin) |
| `LOG_LEVEL`             | `debug` (file mẫu) / `info` (mặc định) | `debug` \| `info` \| `warn` \| `error` |

## API

Prefix `/api/v1`. Chi tiết: [`docs/openapi.yaml`](docs/openapi.yaml) và `docs/api.md` ở thư mục gốc.

| Method | Path              | Quyền           | Mô tả |
| ------ | ----------------- | --------------- | ----- |
| GET    | `/health`         | công khai       | Trạng thái server & DB |
| POST   | `/auth/register`  | công khai       | Đăng ký (role `user`) |
| POST   | `/auth/login`     | công khai       | Đăng nhập, trả JWT |
| GET    | `/auth/me`        | Bearer          | Thông tin user hiện tại |
| GET    | `/users`          | Bearer + admin  | Danh sách user, phân trang `?page=&page_size=` (tối đa 100) |
| GET    | `/users/:id`      | Bearer          | Admin xem mọi user; user thường chỉ xem chính mình |

Envelope:

```json
{ "success": true,  "data": { }, "meta": { "page": 1, "page_size": 20, "total": 1 } }
{ "success": false, "error": { "code": "VALIDATION_ERROR", "message": "Dữ liệu không hợp lệ", "details": { "email": "Email không hợp lệ" } } }
```

Mã lỗi → HTTP status: `BAD_REQUEST` 400, `UNAUTHORIZED` 401, `FORBIDDEN` 403, `NOT_FOUND` 404,
`CONFLICT` 409, `VALIDATION_ERROR` 422, `INTERNAL_ERROR` 500.

## Migration

- File SQL nằm trong `migrations/`, đặt tên theo chuẩn golang-migrate:
  `000002_ten_migration.up.sql` / `000002_ten_migration.down.sql`.
- Các file được nhúng vào binary (`migrations/embed.go`), backend tự chạy `up` khi `AUTO_MIGRATE=true`.
- Chạy thủ công bằng migrate CLI:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
make migrate-up
make migrate-down
make migrate-create name=create_orders_table
```

## Kiểm thử

```bash
go test ./...                    # unit test (auth, utils, config, validators, handlers với fake repository)
make test-integration            # integration test với DB thật
# hoặc:
TEST_DATABASE_URL="postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" \
  go test -tags integration -count=1 ./tests/...
```

Integration test chỉ tạo/xoá user có email dạng `it-*@integration.test`.

## Các lệnh Makefile

```
make run               # chạy server
make dev               # hot reload với air
make build             # build bin/server
make test              # unit test (-race, cần CGO)
make test-short        # unit test không -race
make test-integration  # integration test
make lint              # golangci-lint hoặc go vet
make fmt | tidy | clean
```

## Thêm một module mới (ví dụ `orders`)

1. Tạo migration `migrations/000002_create_orders_table.up.sql` / `.down.sql`.
2. `internal/models/order.go`: entity + DTO request (binding tag) + response.
3. `internal/repositories/order_repository.go`: interface + cài đặt PostgreSQL.
4. `internal/services/order_service.go`: interface + logic, trả `utils.AppError`.
5. `internal/handlers/order_handler.go`: bind input bằng `bindJSON`, trả response bằng `utils.OK/Created/Paginated/Error`.
6. Thêm handler vào `routes.Deps`, khai báo route trong `routes.Register`, wiring trong `cmd/server/main.go`.
7. Viết test cho handler với fake repository (xem `internal/handlers/handlers_test.go`) và cập nhật `docs/openapi.yaml`.
