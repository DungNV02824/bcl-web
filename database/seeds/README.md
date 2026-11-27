# Seeds — dữ liệu khởi tạo

Thư mục này chứa các script SQL nạp **dữ liệu mẫu / dữ liệu khởi tạo** (không phải schema).
Schema do migration của backend quản lý (xem [`backend/migrations/`](../../backend/migrations)).

## Quy ước

- Đặt tên theo thứ tự chạy: `NNN_mo_ta_ngan.sql` (ví dụ `001_admin_user.sql`, `002_sample_data.sql`).
- Mỗi script phải **idempotent** — chạy lại nhiều lần không lỗi, không nhân bản dữ liệu
  (dùng `ON CONFLICT ... DO NOTHING`, `WHERE NOT EXISTS`, ...).
- Bọc trong `BEGIN; ... COMMIT;` để lỗi giữa chừng không để lại dữ liệu dở dang.
- Không đưa dữ liệu thật / thông tin nhạy cảm vào seed.

## Danh sách seed

| File                   | Nội dung                                                         |
| ---------------------- | ---------------------------------------------------------------- |
| `001_admin_user.sql`   | Tài khoản admin mặc định `admin@bcl.local` / `Admin@123`         |

> **Cảnh báo:** Tài khoản admin mặc định chỉ dùng cho dev/staging. Trên production hãy đổi mật khẩu
> ngay sau lần đăng nhập đầu tiên hoặc không chạy seed này.

## Cách chạy

Seed **không** tự chạy khi khởi động container — chạy thủ công sau khi backend đã migrate xong
(backend tự chạy migration khi `AUTO_MIGRATE=true`).

```bash
# Linux / macOS / Git Bash (chạy toàn bộ file *.sql theo thứ tự tên)
./deploy/scripts/seed.sh

# Windows PowerShell
.\deploy\scripts\seed.ps1

# Chạy một file cụ thể
./deploy/scripts/seed.sh database/seeds/001_admin_user.sql
```

Không dùng Docker (PostgreSQL cài trực tiếp):

```bash
psql "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" -f database/seeds/001_admin_user.sql
```

## Tạo bcrypt hash mới

Nếu cần đổi mật khẩu mặc định, sinh hash bcrypt (cost 10) bằng Go:

```go
// go run . — trong một thư mục tạm có go.mod và golang.org/x/crypto
h, _ := bcrypt.GenerateFromPassword([]byte("MatKhauMoi@123"), 10)
fmt.Println(string(h))
```

hoặc bằng `htpasswd` (Apache utils): `htpasswd -bnBC 10 "" 'MatKhauMoi@123' | tr -d ':\n'`.
