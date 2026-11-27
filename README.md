# bcl-web

Monorepo nền tảng (base) cho ứng dụng web gồm **Frontend React + Vite**, **Backend Go (Gin)** và
**PostgreSQL**, đóng gói bằng **Docker Compose** và phục vụ production qua **Nginx**.

Repo cố ý chỉ chứa phần khung sạch theo hướng production cùng một module mẫu **xác thực / người dùng**
(đăng ký, đăng nhập JWT, phân quyền `admin` / `user`) để làm khuôn khi phát triển các module nghiệp vụ.

---

## Mục lục

- [Công nghệ](#công-nghệ)
- [Cấu trúc thư mục](#cấu-trúc-thư-mục)
- [Bắt đầu nhanh](#bắt-đầu-nhanh)
  - [Cách 1: Docker Compose](#cách-1-docker-compose-toàn-bộ-stack)
  - [Cách 2: Chạy local không dùng Docker](#cách-2-chạy-local-không-dùng-docker-cho-app)
- [Lệnh thường dùng](#lệnh-thường-dùng)
- [Tài khoản mặc định](#tài-khoản-mặc-định)
- [Tài liệu](#tài-liệu)

## Công nghệ

| Thành phần | Công nghệ                                                                                          |
| ---------- | -------------------------------------------------------------------------------------------------- |
| Frontend   | React 18, TypeScript (strict), Vite, React Router v6, Axios, Zustand, ESLint (flat) + Prettier, CSS thuần với CSS variables |
| Backend    | Go 1.26+, Gin, pgx/v5 (pgxpool), golang-jwt/v5, bcrypt, golang-migrate (migration embed), log/slog, validator |
| Database   | PostgreSQL 16                                                                                       |
| Hạ tầng    | Docker, Docker Compose, Nginx (phục vụ SPA + reverse proxy `/api/`)                                |

## Cấu trúc thư mục

```text
bcl-web/
├── frontend/                  # React + Vite + TypeScript
│   ├── public/                # File tĩnh (favicon.svg)
│   ├── src/
│   │   ├── assets/            # Hình ảnh, icon import trong code
│   │   ├── components/        # UI dùng chung: Button, Input, Spinner, ErrorBoundary...
│   │   ├── constants/         # Đường dẫn route, storage key...
│   │   ├── contexts/          # React context (ThemeContext)
│   │   ├── hooks/             # Hook dùng chung (useDebounce, useAuth)
│   │   ├── layouts/           # MainLayout (Sidebar + Header), AuthLayout
│   │   ├── modules/           # Module theo nghiệp vụ: auth, users (api.ts, types.ts, hooks.ts, pages/)
│   │   ├── pages/             # Trang chung: Login, Register, Dashboard, NotFound, Forbidden
│   │   ├── routes/            # router.tsx (lazy load), AppRouter, ProtectedRoute, GuestRoute
│   │   ├── services/          # httpClient (axios) — gắn token, bóc envelope, xử lý 401
│   │   ├── stores/            # Zustand store (authStore có persist)
│   │   ├── styles/            # variables.css, global.css, components.css, layout.css
│   │   ├── types/             # Kiểu dữ liệu API envelope, User...
│   │   ├── utils/             # Hàm tiện ích
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── .env.example / .env.development / .env.production
│   ├── package.json
│   └── vite.config.ts
│
├── backend/                   # Go + Gin
│   ├── cmd/server/            # main.go — điểm khởi chạy
│   ├── internal/
│   │   ├── auth/              # JWT manager, hash/compare mật khẩu
│   │   ├── config/            # Đọc & validate cấu hình từ env
│   │   ├── handlers/          # HTTP handler (Health, Auth, User)
│   │   ├── middleware/        # RequestID, Logger, Recovery, CORS, Auth, RequireRole
│   │   ├── models/            # Entity, DTO, pagination
│   │   ├── repositories/      # Truy cập DB (interface + Postgres)
│   │   ├── routes/            # Đăng ký route /api/v1
│   │   ├── server/            # Bọc http.Server (Start/Shutdown)
│   │   ├── services/          # Nghiệp vụ (AuthService, UserService)
│   │   ├── utils/             # Response envelope, AppError, phân trang
│   │   └── validators/        # Validator tuỳ biến + dịch lỗi validate
│   ├── pkg/                   # Thư viện tái sử dụng: database, logger
│   ├── migrations/            # Migration SQL (golang-migrate) — NGUỒN CHUẨN của schema
│   ├── docs/openapi.yaml      # Đặc tả OpenAPI 3.0
│   ├── tests/                 # Integration test (build tag "integration")
│   ├── Makefile
│   └── .env.example
│
├── database/
│   ├── migrations/            # Script DBA ngoài vòng đời app (xem README bên trong)
│   ├── seeds/                 # Dữ liệu khởi tạo (001_admin_user.sql)
│   └── backups/               # Nơi lưu file backup (bị gitignore)
│
├── deploy/
│   ├── docker/                # backend.Dockerfile, frontend.Dockerfile
│   ├── nginx/nginx.conf       # Cấu hình Nginx production
│   └── scripts/               # seed, backup, restore, deploy (.sh và .ps1)
│
├── docs/                      # Tài liệu kiến trúc, API, triển khai
├── docker-compose.yml
├── .env.example               # Biến ghi đè cho docker compose
├── .editorconfig
├── .gitattributes             # Ép LF cho *.sh / Dockerfile (tránh CRLF trên Windows)
└── .gitignore
```

## Bắt đầu nhanh

### Yêu cầu

- **Node.js** 22.x, **npm** 10.x
- **Go** 1.26 trở lên (theo directive `go` trong `backend/go.mod`; image Docker dùng Go 1.27)
- **Docker** + Docker Compose v2 (bắt buộc với cách 1, khuyến nghị cho PostgreSQL ở cách 2)
- Trên Windows: dùng **Git Bash** cho file `.sh` hoặc dùng bản `.ps1` trong PowerShell

### Cách 1: Docker Compose (toàn bộ stack)

```bash
# 1. (Tuỳ chọn) tạo file ghi đè biến môi trường
cp .env.example .env

# 2. Build và chạy postgres + backend + frontend
docker compose up -d --build

# 3. Nạp dữ liệu seed (tài khoản admin) — backend đã tự chạy migration khi khởi động
./deploy/scripts/seed.sh            # Git Bash / Linux / macOS
.\deploy\scripts\seed.ps1           # Windows PowerShell
```

Truy cập:

| Địa chỉ                              | Mô tả                                  |
| ------------------------------------ | -------------------------------------- |
| http://localhost                     | Frontend (Nginx), `/api/` proxy sang backend |
| http://localhost:8080/api/v1/health  | Backend trực tiếp                      |
| `localhost:5432`                     | PostgreSQL (`bcl` / `bcl_secret`, DB `bcl_web`) |

> **Windows:** nếu cổng 80 (IIS) hoặc 5432 (PostgreSQL cài sẵn) đã bị chiếm, đặt `FRONTEND_PORT` /
> `POSTGRES_PORT` trong `.env` ở thư mục gốc (ví dụ `8088` / `15432`). Xem
> [docs/deployment.md](docs/deployment.md#3-chạy-bằng-docker-compose).

### Cách 2: Chạy local (không dùng Docker cho app)

Chỉ chạy PostgreSQL bằng Docker (hoặc dùng PostgreSQL 16 cài sẵn trên máy):

```bash
docker compose up -d postgres
```

**Backend** (terminal 1):

```bash
cd backend
cp .env.example .env      # chỉnh nếu cần; DB_HOST=localhost
go mod download
go run ./cmd/server       # hoặc: make run   (hot reload: air)
```

Backend chạy tại http://localhost:8080 và tự chạy migration khi `AUTO_MIGRATE=true`.

**Seed dữ liệu** (sau khi backend đã khởi động lần đầu):

```bash
./deploy/scripts/seed.sh                 # nếu postgres chạy bằng docker compose
# hoặc với PostgreSQL cài trực tiếp:
psql "postgres://bcl:bcl_secret@localhost:5432/bcl_web?sslmode=disable" -f database/seeds/001_admin_user.sql
```

**Frontend** (terminal 2):

```bash
cd frontend
npm install
npm run dev
```

Mở http://localhost:5173 — Vite dev server proxy `/api` sang `http://localhost:8080`.

## Lệnh thường dùng

### Frontend (`frontend/`)

| Lệnh                 | Mô tả                                  |
| -------------------- | -------------------------------------- |
| `npm run dev`        | Dev server (cổng 5173)                 |
| `npm run build`      | Kiểm tra kiểu + build production (`dist/`) |
| `npm run preview`    | Xem thử bản build                      |
| `npm run lint`       | ESLint                                 |
| `npm run typecheck`  | Kiểm tra kiểu TypeScript               |
| `npm run format`     | Prettier                               |

### Backend (`backend/`)

| Lệnh                 | Mô tả                                           |
| -------------------- | ----------------------------------------------- |
| `make run`           | Chạy server                                     |
| `make build`         | Build binary vào `bin/`                         |
| `make test`          | Chạy unit test                                  |
| `make lint`          | Lint (go vet / golangci-lint)                   |
| `make migrate-up`    | Chạy migration bằng migrate CLI (tuỳ chọn)      |
| `make migrate-down`  | Rollback migration                              |
| `make test-integration` | Integration test với DB thật (cần `TEST_DATABASE_URL`; tương đương `go test -tags=integration ./tests/...`) |

### Hạ tầng (thư mục gốc)

| Lệnh                                   | Mô tả                                        |
| -------------------------------------- | -------------------------------------------- |
| `docker compose up -d --build`         | Build và chạy toàn bộ stack                  |
| `docker compose logs -f backend`       | Xem log backend                              |
| `docker compose down`                  | Dừng stack (giữ dữ liệu)                     |
| `docker compose down -v`               | Dừng stack và **xoá dữ liệu** database       |
| `./deploy/scripts/seed.sh`             | Nạp seed (`seed.ps1` trên Windows)           |
| `./deploy/scripts/backup.sh`           | Backup DB vào `database/backups/` (`backup.ps1`) |
| `./deploy/scripts/restore.sh <file>`   | Khôi phục DB từ backup (`restore.ps1`)       |
| `./deploy/scripts/deploy.sh`           | `git pull` + build + chạy lại trên server    |

## Tài khoản mặc định

Sau khi chạy seed:

| Email             | Mật khẩu    | Vai trò |
| ----------------- | ----------- | ------- |
| `admin@bcl.local` | `Admin@123` | admin   |

> **Cảnh báo:** chỉ dùng cho dev/staging. Trên production phải đổi mật khẩu và đặt `JWT_SECRET` mạnh.

## Tài liệu

- [docs/architecture.md](docs/architecture.md) — Kiến trúc, luồng request, quy ước thư mục, cách thêm module mới
- [docs/api.md](docs/api.md) — Hợp đồng API, envelope, mã lỗi, ví dụ curl
- [docs/deployment.md](docs/deployment.md) — Chạy local, Docker Compose, biến môi trường, migration, seed, backup, checklist production
- [backend/docs/openapi.yaml](backend/docs/openapi.yaml) — Đặc tả OpenAPI 3.0
- [database/seeds/README.md](database/seeds/README.md) — Quy ước seed
- [database/migrations/README.md](database/migrations/README.md) — Quy ước migration
