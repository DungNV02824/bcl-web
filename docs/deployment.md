# Hướng dẫn chạy & triển khai

## 1. Cổng mặc định

| Thành phần          | Cổng  | Ghi chú                                          |
| ------------------- | ----- | ------------------------------------------------ |
| Frontend dev (Vite) | 5173  | Proxy `/api` → `http://localhost:8080`           |
| Backend             | 8080  |                                                  |
| PostgreSQL          | 5432  |                                                  |
| Nginx (Docker)      | 80    | Phục vụ frontend build + proxy `/api/` → `backend:8080` |

## 2. Chạy local không dùng Docker cho app

### 2.1. PostgreSQL

Cách nhanh nhất là chỉ chạy container database:

```bash
docker compose up -d postgres
```

Hoặc dùng PostgreSQL 16 cài trực tiếp, tạo user và database:

```sql
CREATE USER bcl WITH PASSWORD 'bcl_secret';
CREATE DATABASE bcl_web OWNER bcl;
```

### 2.2. Backend

```bash
cd backend
cp .env.example .env          # Windows PowerShell: Copy-Item .env.example .env
go mod download
go run ./cmd/server           # hoặc: make run
```

- Backend đọc `backend/.env` nếu có (không bắt buộc — biến môi trường hệ thống được ưu tiên).
- Với `AUTO_MIGRATE=true`, migration trong `backend/migrations/` tự chạy khi khởi động.
- Hot reload (tuỳ chọn): cài [air](https://github.com/air-verse/air) rồi chạy `air` trong `backend/` (dùng `.air.toml`).

Kiểm tra: `curl http://localhost:8080/api/v1/health`

### 2.3. Seed dữ liệu

```bash
./deploy/scripts/seed.sh      # postgres chạy bằng docker compose (Git Bash / Linux / macOS)
.\deploy\scripts\seed.ps1     # Windows PowerShell

# PostgreSQL cài trực tiếp
psql "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" -f database/seeds/001_admin_user.sql
```

### 2.4. Frontend

```bash
cd frontend
npm install
npm run dev
```

Mở http://localhost:5173, đăng nhập `admin@bcl.local` / `Admin@123`.

## 3. Chạy bằng Docker Compose

```bash
cp .env.example .env              # tuỳ chọn, chỉnh biến ghi đè
docker compose up -d --build      # build image và chạy postgres + backend + frontend
./deploy/scripts/seed.sh          # nạp seed (lần đầu)
docker compose ps                 # trạng thái + health
docker compose logs -f backend    # log backend
```

Thứ tự khởi động được đảm bảo bằng healthcheck: `postgres` healthy → `backend` (tự migrate) healthy → `frontend`.

| Service    | Image / Build                                                     | Cổng host |
| ---------- | ----------------------------------------------------------------- | --------- |
| `postgres` | `postgres:16-alpine`, volume `pgdata`                             | 5432      |
| `backend`  | `deploy/docker/backend.Dockerfile` (context `./backend`)          | 8080      |
| `frontend` | `deploy/docker/frontend.Dockerfile` (context `./frontend`), mount `deploy/nginx/nginx.conf` | 80 |

Ghi chú:

- `nginx.conf` nằm ngoài build context của frontend nên được **mount** vào
  `/etc/nginx/conf.d/default.conf` thay vì `COPY`. Sửa cấu hình xong chỉ cần
  `docker compose restart frontend`.
- Nginx phân giải lại tên `backend` qua DNS nội bộ của Docker (`resolver 127.0.0.11` +
  `server backend:8080 resolve`), nên khi container backend được tạo lại với IP mới
  (ví dụ `deploy.sh`) không cần restart frontend.
- Biến `VITE_*` được đóng băng vào bundle **lúc build**; đổi giá trị phải build lại image frontend.
- Dừng: `docker compose down` (giữ dữ liệu) · `docker compose down -v` (xoá cả volume dữ liệu).
- Tên project Compose là `bcl-web` (khai báo `name:` trong `docker-compose.yml`), volume thực tế là `bcl-web_pgdata`.
- **Trùng cổng trên Windows:** cổng 80 thường bị IIS (dịch vụ `W3SVC`) chiếm, cổng 5432 bị
  PostgreSQL cài trực tiếp (dịch vụ `postgresql-x64-*`) chiếm → `docker compose up` báo lỗi
  "port is already allocated / bind". Cách xử lý: tạo `.env` ở thư mục gốc và đổi cổng host, ví dụ
  `FRONTEND_PORT=8088` và `POSTGRES_PORT=15432`, rồi truy cập http://localhost:8088. Khi chạy backend
  local (mục 2) với postgres trong Docker ở cổng khác, sửa `DB_PORT` trong `backend/.env` cho khớp.
  Kiểm tra cổng đang bị dùng: `netstat -ano | findstr :80` (PowerShell/cmd).

## 4. Biến môi trường

### 4.1. Backend (`backend/.env`, `backend/.env.example`)

| Biến                    | Mặc định                  | Mô tả                                                      |
| ----------------------- | ------------------------- | ---------------------------------------------------------- |
| `APP_ENV`               | `development`             | `development` \| `staging` \| `production`                 |
| `APP_NAME`              | `bcl-web`                 | Tên ứng dụng (log)                                         |
| `APP_VERSION`           | `0.1.0`                   | Trả về trong `/health`                                     |
| `HTTP_HOST`             | `0.0.0.0`                 | Địa chỉ lắng nghe                                          |
| `HTTP_PORT`             | `8080`                    | Cổng HTTP                                                  |
| `HTTP_READ_TIMEOUT`     | `15s`                     | Go duration                                                |
| `HTTP_WRITE_TIMEOUT`    | `15s`                     | Go duration                                                |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s`                     | Thời gian tối đa graceful shutdown                         |
| `DB_HOST`               | `localhost`               | Trong Docker Compose là `postgres`                         |
| `DB_PORT`               | `5432`                    |                                                            |
| `DB_USER`               | `bcl`                     |                                                            |
| `DB_PASSWORD`           | `bcl_secret`              | **Đổi trên production**                                    |
| `DB_NAME`               | `bcl_web`                 |                                                            |
| `DB_SSLMODE`            | `disable`                 | `require` / `verify-full` khi DB ở máy khác                |
| `DB_MAX_CONNS`          | `10`                      | Kích thước tối đa pgxpool                                  |
| `DB_MIN_CONNS`          | `2`                       | Số kết nối giữ sẵn                                         |
| `AUTO_MIGRATE`          | `true`                    | Tự chạy migration khi khởi động                            |
| `JWT_SECRET`            | `change-me-in-production` | **Bắt buộc đổi**; backend từ chối khởi động nếu để mặc định khi `APP_ENV=production` |
| `JWT_EXPIRES_IN`        | `24h`                     | Thời hạn token (Go duration)                               |
| `CORS_ALLOWED_ORIGINS`  | `http://localhost:5173`   | Danh sách origin, phân tách bằng dấu phẩy                  |
| `LOG_LEVEL`             | `debug`                   | `debug` \| `info` \| `warn` \| `error` (giá trị trong `.env.example`; nếu không đặt biến, code mặc định `info`) |

### 4.2. Frontend (`frontend/.env*`)

| Biến                | Giá trị                    | Mô tả                                             |
| ------------------- | -------------------------- | ------------------------------------------------- |
| `VITE_APP_NAME`     | `BCL Web`                  | Tên hiển thị                                      |
| `VITE_API_BASE_URL` | `/api/v1`                  | Luôn là đường dẫn tương đối (dev: Vite proxy, prod: Nginx) |
| `VITE_APP_ENV`      | `development` / `production` | Môi trường build                               |

`.env.development` và `.env.production` được commit (không chứa secret); `.env` / `.env.local` thì không.

### 4.3. Docker Compose (`.env` ở thư mục gốc, mẫu `.env.example`)

| Biến                   | Mặc định                                   | Mô tả                                       |
| ---------------------- | ------------------------------------------ | ------------------------------------------- |
| `APP_ENV`              | `development`                              | Truyền vào backend và `VITE_APP_ENV`        |
| `APP_VERSION`          | `0.1.0`                                    | Tag image + `/health`                       |
| `LOG_LEVEL`            | `info`                                     |                                             |
| `TZ`                   | `Asia/Ho_Chi_Minh`                         | Múi giờ container                           |
| `POSTGRES_USER`        | `bcl`                                      | Dùng chung cho postgres và backend          |
| `POSTGRES_PASSWORD`    | `bcl_secret`                               |                                             |
| `POSTGRES_DB`          | `bcl_web`                                  |                                             |
| `JWT_SECRET`           | `change-me-in-production`                  |                                             |
| `JWT_EXPIRES_IN`       | `24h`                                      |                                             |
| `CORS_ALLOWED_ORIGINS` | `http://localhost,http://localhost:5173`   |                                             |
| `FRONTEND_PORT`        | `80`                                       | Cổng host của Nginx                         |
| `BACKEND_PORT`         | `8080`                                     | Cổng host của backend                       |
| `POSTGRES_PORT`        | `5432`                                     | Cổng host của PostgreSQL                    |

## 5. Migration

- **Nguồn chuẩn**: `backend/migrations/` (định dạng golang-migrate, embed vào binary).
- Tự chạy khi backend khởi động nếu `AUTO_MIGRATE=true` (mặc định).
- Chạy tay bằng [migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate):

```bash
migrate -path backend/migrations \
  -database "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" up
migrate -path backend/migrations \
  -database "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" down 1
```

hoặc `make migrate-up` / `make migrate-down` trong `backend/`.

- `database/migrations/` chỉ dành cho script DBA ngoài vòng đời ứng dụng — xem
  [database/migrations/README.md](../database/migrations/README.md).

## 6. Seed dữ liệu

| Lệnh                                                     | Mô tả                                   |
| -------------------------------------------------------- | --------------------------------------- |
| `./deploy/scripts/seed.sh`                               | Chạy mọi `database/seeds/*.sql` theo thứ tự tên |
| `./deploy/scripts/seed.sh database/seeds/001_admin_user.sql` | Chạy một file                       |
| `.\deploy\scripts\seed.ps1 [-Files <path>...]`           | Bản PowerShell                          |

Seed chạy bên trong container `postgres` (`docker compose exec`), idempotent, có thể chạy lại.
Chi tiết: [database/seeds/README.md](../database/seeds/README.md).

## 7. Backup & khôi phục

### Backup

```bash
./deploy/scripts/backup.sh                       # -> database/backups/bcl_web_YYYYmmdd_HHMMSS.dump
BACKUP_KEEP_DAYS=14 ./deploy/scripts/backup.sh   # đồng thời xoá bản cũ hơn 14 ngày
```

```powershell
.\deploy\scripts\backup.ps1
.\deploy\scripts\backup.ps1 -KeepDays 14
```

- Định dạng `pg_dump --format=custom` (đã nén, khôi phục bằng `pg_restore`).
- `database/backups/` bị gitignore (chỉ giữ `.gitkeep`). Trên production nên đồng bộ thư mục
  này ra nơi lưu trữ ngoài server (S3, NAS...).

Lập lịch backup hằng ngày lúc 2h sáng (Linux, `crontab -e`):

```cron
0 2 * * * cd /opt/bcl-web && BACKUP_KEEP_DAYS=14 ./deploy/scripts/backup.sh >> /var/log/bcl-backup.log 2>&1
```

Trên Windows dùng Task Scheduler chạy:
`powershell -NoProfile -ExecutionPolicy Bypass -File C:\bcl-web\deploy\scripts\backup.ps1 -KeepDays 14`.

### Khôi phục

```bash
docker compose stop backend
./deploy/scripts/restore.sh database/backups/bcl_web_20250101_020000.dump   # thêm -y để bỏ xác nhận
docker compose start backend
```

```powershell
docker compose stop backend
.\deploy\scripts\restore.ps1 database\backups\bcl_web_20250101_020000.dump
docker compose start backend
```

Hỗ trợ `.dump` (pg_restore `--clean --if-exists`, trong một transaction) và `.sql`
(`restore.sh` hỗ trợ thêm `.sql.gz`).

## 8. Triển khai lên server

Yêu cầu server: Linux, Docker Engine + Compose v2, git.

Lần đầu:

```bash
git clone <repo-url> /opt/bcl-web
cd /opt/bcl-web
cp .env.example .env
# Sửa .env: APP_ENV=production, JWT_SECRET, POSTGRES_PASSWORD, CORS_ALLOWED_ORIGINS, LOG_LEVEL=info
chmod +x deploy/scripts/*.sh
./deploy/scripts/deploy.sh
./deploy/scripts/seed.sh            # tuỳ chọn — sau đó đổi mật khẩu admin ngay
```

Các lần cập nhật sau:

```bash
./deploy/scripts/deploy.sh                          # git pull --ff-only + build + up -d
BACKUP_BEFORE_DEPLOY=1 ./deploy/scripts/deploy.sh   # backup DB trước khi deploy
BRANCH=release ./deploy/scripts/deploy.sh           # deploy nhánh chỉ định
```

`deploy.sh` dừng lại nếu working tree có thay đổi chưa commit, chờ `/api/v1/health` phản hồi
rồi dọn image cũ.

### HTTPS

`deploy/nginx/nginx.conf` chỉ lắng nghe cổng 80. Với production nên đặt một reverse proxy
TLS phía trước (Caddy, Traefik, Nginx trên host với Let's Encrypt, hoặc load balancer của cloud)
trỏ về cổng `FRONTEND_PORT`.

## 9. Checklist production

- [ ] `APP_ENV=production`, `LOG_LEVEL=info` (hoặc `warn`).
- [ ] `JWT_SECRET` ngẫu nhiên, đủ dài (`openssl rand -base64 48`), không commit.
- [ ] `POSTGRES_PASSWORD` mạnh, khác giá trị mặc định.
- [ ] Không publish cổng `5432` (và `8080` nếu không cần) ra Internet: xoá mapping `ports`
      tương ứng trong `docker-compose.yml` hoặc chặn bằng firewall.
- [ ] `CORS_ALLOWED_ORIGINS` chỉ chứa domain thật (hoặc để same-origin qua Nginx).
- [ ] Bật HTTPS ở lớp proxy phía trước.
- [ ] Đổi mật khẩu / xoá tài khoản `admin@bcl.local` sau khi seed.
- [ ] Lập lịch backup tự động + đồng bộ ra ngoài server; thử khôi phục định kỳ.
- [ ] Giám sát `GET /api/v1/health` (uptime monitor) và thu thập log JSON của backend.
- [ ] Giới hạn tài nguyên container (`deploy.resources` / `mem_limit`) nếu server dùng chung.
- [ ] Kiểm tra lại `docker compose ps` — mọi service ở trạng thái `healthy`.
