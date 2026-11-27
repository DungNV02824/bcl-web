# Tài liệu API

Đặc tả máy đọc được: [`backend/docs/openapi.yaml`](../backend/docs/openapi.yaml) (OpenAPI 3.0).
Tài liệu này là bản tóm tắt cho người đọc kèm ví dụ `curl`.

## Tổng quan

| Mục            | Giá trị                                                          |
| -------------- | ---------------------------------------------------------------- |
| Base URL (dev) | `http://localhost:8080/api/v1` (trực tiếp) hoặc `http://localhost:5173/api/v1` (qua Vite proxy) |
| Base URL (Docker / production) | `http://<domain>/api/v1` (qua Nginx)             |
| Định dạng      | JSON (`Content-Type: application/json`), UTF-8                   |
| Xác thực       | JWT HS256 — header `Authorization: Bearer <access_token>`         |
| Thời gian      | Chuỗi RFC3339, ví dụ `2025-01-15T08:30:00Z`                       |

Mỗi response có header `X-Request-ID` (sinh tự động nếu client không gửi) để tra log.

## Envelope (định dạng response chung)

**Thành công**

```json
{
  "success": true,
  "data": { },
  "meta": { "page": 1, "page_size": 20, "total": 42 }
}
```

`meta` chỉ xuất hiện ở endpoint có phân trang.

**Lỗi**

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Dữ liệu không hợp lệ",
    "details": { "email": "Email không hợp lệ", "password": "Tối thiểu 8 ký tự" }
  }
}
```

`details` là tuỳ chọn; với `VALIDATION_ERROR` đây là map `tên_trường -> thông báo`.

### Mã lỗi

| `error.code`       | HTTP status | Khi nào                                                    |
| ------------------ | ----------- | ---------------------------------------------------------- |
| `BAD_REQUEST`      | 400         | Body không phải JSON hợp lệ, tham số sai kiểu              |
| `VALIDATION_ERROR` | 422         | Dữ liệu vi phạm ràng buộc (email sai định dạng, mật khẩu < 8 ký tự...) |
| `UNAUTHORIZED`     | 401         | Thiếu / sai / hết hạn token; sai email hoặc mật khẩu khi login |
| `FORBIDDEN`        | 403         | Đã đăng nhập nhưng không đủ quyền (ví dụ không phải admin) |
| `NOT_FOUND`        | 404         | Không tìm thấy tài nguyên hoặc route                       |
| `CONFLICT`         | 409         | Trùng dữ liệu duy nhất (email đã tồn tại)                  |
| `INTERNAL_ERROR`   | 500         | Lỗi không mong đợi phía server (chi tiết chỉ ghi vào log)  |

> Client nên phân nhánh theo `error.code` thay vì chỉ theo HTTP status.

## Đối tượng User

```json
{
  "id": 1,
  "email": "admin@bcl.local",
  "full_name": "Quản trị viên",
  "role": "admin",
  "created_at": "2025-01-15T08:30:00Z",
  "updated_at": "2025-01-15T08:30:00Z"
}
```

| Trường       | Kiểu                  | Ghi chú                        |
| ------------ | --------------------- | ------------------------------ |
| `id`         | number                | BIGSERIAL                      |
| `email`      | string                | duy nhất                       |
| `full_name`  | string                |                                |
| `role`       | `"admin"` \| `"user"` | mặc định `user` khi đăng ký    |
| `created_at` | string (RFC3339)      |                                |
| `updated_at` | string (RFC3339)      |                                |

`password_hash` **không bao giờ** được trả về.

## JWT

- Thuật toán: HS256, khoá ký `JWT_SECRET`.
- Claims: `sub` (id user dạng chuỗi), `email`, `role`, `iat`, `exp`.
- Thời hạn: `JWT_EXPIRES_IN` (Go duration, mặc định `24h`). Trường `expires_in` trong response tính bằng **giây**.

## Endpoints

| Method | Path                    | Auth            | Mô tả                         |
| ------ | ----------------------- | --------------- | ----------------------------- |
| GET    | `/api/v1/health`        | —               | Trạng thái service + DB       |
| POST   | `/api/v1/auth/register` | —               | Đăng ký tài khoản             |
| POST   | `/api/v1/auth/login`    | —               | Đăng nhập, nhận token         |
| GET    | `/api/v1/auth/me`       | Bearer          | Thông tin user hiện tại       |
| GET    | `/api/v1/users`         | Bearer + admin  | Danh sách user (phân trang)   |
| GET    | `/api/v1/users/:id`     | Bearer          | Chi tiết một user             |

Các ví dụ dưới đây dùng biến:

```bash
API=http://localhost:8080/api/v1
```

### GET /health

```bash
curl -s $API/health
```

```json
{ "success": true, "data": { "status": "ok", "db": "ok", "version": "0.1.0" } }
```

`db` là `"down"` khi không kết nối được PostgreSQL.

### POST /auth/register

Body:

| Trường      | Bắt buộc | Ràng buộc        |
| ----------- | -------- | ---------------- |
| `email`     | có       | email hợp lệ     |
| `password`  | có       | tối thiểu 8 ký tự |
| `full_name` | có       |                  |

```bash
curl -s -X POST $API/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"an.nguyen@example.com","password":"MatKhau@123","full_name":"Nguyễn Văn An"}'
```

`201 Created`:

```json
{
  "success": true,
  "data": {
    "user": { "id": 2, "email": "an.nguyen@example.com", "full_name": "Nguyễn Văn An", "role": "user",
              "created_at": "2025-01-15T08:30:00Z", "updated_at": "2025-01-15T08:30:00Z" },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 86400
  }
}
```

Lỗi: `422 VALIDATION_ERROR` (dữ liệu sai), `409 CONFLICT` (email đã tồn tại).

### POST /auth/login

```bash
curl -s -X POST $API/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@bcl.local","password":"Admin@123"}'
```

`200 OK` — `data` có cùng cấu trúc với register (`user`, `access_token`, `expires_in`).

Lỗi: `401 UNAUTHORIZED` khi sai email hoặc mật khẩu (không tiết lộ trường nào sai).

Lưu token vào biến để dùng tiếp:

```bash
TOKEN=$(curl -s -X POST $API/auth/login -H "Content-Type: application/json" \
  -d '{"email":"admin@bcl.local","password":"Admin@123"}' | jq -r '.data.access_token')
```

### GET /auth/me

```bash
curl -s $API/auth/me -H "Authorization: Bearer $TOKEN"
```

`200 OK` — `data` là đối tượng User. Lỗi: `401 UNAUTHORIZED`.

### GET /users

Chỉ dành cho `role = admin`.

| Query       | Mặc định | Ghi chú                      |
| ----------- | -------- | ---------------------------- |
| `page`      | `1`      | ≥ 1; giá trị không hợp lệ được đưa về mặc định |
| `page_size` | `20`     | 1–100; lớn hơn 100 bị giới hạn về 100, không hợp lệ về mặc định |

```bash
curl -s "$API/users?page=1&page_size=20" -H "Authorization: Bearer $TOKEN"
```

```json
{
  "success": true,
  "data": [
    { "id": 2, "email": "an.nguyen@example.com", "full_name": "Nguyễn Văn An", "role": "user",
      "created_at": "2025-01-15T08:30:00Z", "updated_at": "2025-01-15T08:30:00Z" }
  ],
  "meta": { "page": 1, "page_size": 20, "total": 2 }
}
```

Lỗi: `401 UNAUTHORIZED`, `403 FORBIDDEN` (không phải admin).

### GET /users/:id

```bash
curl -s $API/users/1 -H "Authorization: Bearer $TOKEN"
```

`200 OK` — `data` là đối tượng User.

Admin xem được mọi user; user thường chỉ xem được **chính mình** (`id` trùng `sub` trong token).

Lỗi: `400 BAD_REQUEST` (id không phải số nguyên dương), `401 UNAUTHORIZED`,
`403 FORBIDDEN` (user thường xem user khác), `404 NOT_FOUND`.

## Ví dụ PowerShell (Windows)

```powershell
$api = 'http://localhost:8080/api/v1'
$body = @{ email = 'admin@bcl.local'; password = 'Admin@123' } | ConvertTo-Json
$login = Invoke-RestMethod -Method Post -Uri "$api/auth/login" -ContentType 'application/json' -Body $body
$headers = @{ Authorization = "Bearer $($login.data.access_token)" }
Invoke-RestMethod -Uri "$api/users?page=1&page_size=20" -Headers $headers
```
