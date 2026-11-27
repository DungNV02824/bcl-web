# Kiến trúc hệ thống

## 1. Tổng quan

```mermaid
flowchart LR
    Browser["Trình duyệt<br/>(React SPA)"]
    subgraph Docker["Docker Compose / Server"]
        Nginx["Nginx :80<br/>static + reverse proxy"]
        Backend["Backend Go/Gin :8080"]
        DB[("PostgreSQL 16 :5432")]
    end
    Browser -- "GET /, /assets/*" --> Nginx
    Browser -- "/api/v1/*" --> Nginx
    Nginx -- "proxy_pass /api/" --> Backend
    Backend -- "pgxpool" --> DB
```

- **Production / Docker**: Nginx phục vụ bản build tĩnh của frontend và proxy `/api/` sang backend.
  Frontend và API cùng origin nên không phát sinh CORS.
- **Dev local**: Vite dev server (`:5173`) phục vụ frontend và proxy `/api` sang `http://localhost:8080`.
  Frontend luôn gọi API qua đường dẫn tương đối `VITE_API_BASE_URL=/api/v1`.

## 2. Backend — kiến trúc phân lớp

```mermaid
flowchart TB
    R["routes<br/>(đăng ký /api/v1)"] --> M["middleware<br/>RequestID · Logger · Recovery · CORS · Auth · RequireRole"]
    M --> H["handlers<br/>(bind + validate request, gọi service, trả envelope)"]
    H --> S["services<br/>(nghiệp vụ, interface)"]
    S --> Repo["repositories<br/>(interface + Postgres impl)"]
    Repo --> P[("pgxpool → PostgreSQL")]
    S -.-> A["auth<br/>(JWT, bcrypt)"]
    H -.-> U["utils<br/>(response, AppError, pagination)"]
    H -.-> V["validators"]
```

| Lớp              | Trách nhiệm                                                                 | Không được làm                         |
| ---------------- | --------------------------------------------------------------------------- | -------------------------------------- |
| `routes`         | Gắn handler + middleware vào nhóm route                                      | Chứa logic                             |
| `middleware`     | Cắt ngang: request id, log, recover panic, CORS, xác thực JWT, phân quyền   | Truy cập DB trực tiếp                  |
| `handlers`       | Parse/validate input, gọi service, map kết quả/lỗi sang envelope HTTP       | Viết SQL, chứa nghiệp vụ               |
| `services`       | Nghiệp vụ, điều phối repository, trả `AppError` có ý nghĩa                  | Phụ thuộc Gin / `http`                  |
| `repositories`   | Truy vấn SQL qua pgx, map lỗi DB (`23505` → `ErrConflict`, no rows → `ErrNotFound`) | Biết về HTTP                    |
| `models`         | Entity, DTO request/response, cấu trúc phân trang                           |                                        |
| `auth`           | Tạo/parse JWT, hash/so sánh mật khẩu                                        |                                        |
| `config`         | Đọc env, giá trị mặc định, validate (chặn `JWT_SECRET` mặc định ở production) |                                     |
| `pkg/*`          | Thư viện tái sử dụng, không phụ thuộc `internal` (database, logger)        | Import `internal/...`                  |

Phụ thuộc chỉ đi **một chiều từ trên xuống**; các lớp giao tiếp qua **interface** nên có thể
thay repository bằng bản giả (fake) khi unit test handler/service.

### Luồng một request (ví dụ `GET /api/v1/users`)

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant N as Nginx
    participant MW as Middleware
    participant H as UserHandler
    participant S as UserService
    participant R as UserRepository
    participant DB as PostgreSQL

    C->>N: GET /api/v1/users?page=1 (Bearer token)
    N->>MW: proxy_pass backend:8080
    MW->>MW: RequestID → Logger → Recovery → CORS
    MW->>MW: Auth: parse JWT, đặt user id/role vào context
    MW->>MW: RequireRole(admin)
    alt token sai / thiếu quyền
        MW-->>C: 401 UNAUTHORIZED / 403 FORBIDDEN
    end
    MW->>H: List(c)
    H->>H: Parse page, page_size
    H->>S: List(ctx, pagination)
    S->>R: List(ctx, limit, offset) + Count(ctx)
    R->>DB: SELECT ... ORDER BY created_at DESC LIMIT/OFFSET
    DB-->>R: rows
    R-->>S: []User, total
    S-->>H: []User, total
    H-->>C: 200 {"success":true,"data":[...],"meta":{...}}
```

### Khởi động & tắt backend

1. Nạp `.env` (nếu có) → đọc & validate `Config`.
2. Khởi tạo logger `slog` theo `LOG_LEVEL` (JSON ở production, text ở dev).
3. Kết nối `pgxpool`; nếu `AUTO_MIGRATE=true` chạy migration embed (`backend/migrations`).
4. Dựng router Gin, chạy `http.Server` với timeout cấu hình.
5. Nhận `SIGINT`/`SIGTERM` → `Shutdown` trong `HTTP_SHUTDOWN_TIMEOUT`, đóng pool DB.

## 3. Frontend — cấu trúc

```mermaid
flowchart TB
    main["main.tsx"] --> App["App.tsx<br/>(ThemeProvider, ErrorBoundary)"]
    App --> Router["routes/AppRouter + router.tsx<br/>(lazy pages)"]
    Router --> GR["GuestRoute<br/>(login, register)"]
    Router --> PR["ProtectedRoute<br/>(cần token)"]
    GR --> AL["AuthLayout"] --> P1["pages/*"]
    PR --> ML["MainLayout<br/>(Sidebar + Header)"] --> P2["pages/* · modules/*/pages"]
    P2 --> Hooks["modules/*/hooks.ts · hooks/*"]
    Hooks --> API["modules/*/api"]
    API --> HC["services/httpClient (axios)"]
    HC --> Store["stores/authStore (zustand persist)"]
```

- `services/httpClient`: `baseURL = VITE_API_BASE_URL`, tự gắn `Authorization: Bearer`,
  bóc envelope (trả `data` / `meta`), chuyển lỗi thành `ApiError` có `code`, `status`, `details`;
  gặp `401` thì logout và chuyển về `/login`.
- `stores/authStore`: lưu `token` + `user`, persist vào `localStorage`.
- `routes`: `ProtectedRoute` chặn khi chưa đăng nhập, `GuestRoute` chặn trang login/register khi đã đăng nhập.

## 4. Quy ước thư mục

### Frontend (`frontend/src`)

| Thư mục        | Đặt gì                                                       | Quy ước                                         |
| -------------- | ------------------------------------------------------------ | ----------------------------------------------- |
| `components/`  | UI thuần, tái sử dụng, không gọi API                         | Mỗi component một thư mục / file `PascalCase.tsx`, export qua `index.ts` |
| `layouts/`     | Khung trang (MainLayout, AuthLayout)                        |                                                 |
| `pages/`       | Trang chung không thuộc module nghiệp vụ                    | Hậu tố `Page`                                   |
| `modules/<x>/` | Mọi thứ của một nghiệp vụ: `api.ts`, `types.ts`, `hooks.ts`, `pages/`, `components/`, `index.ts` | Module không import nội bộ của module khác — chỉ qua `index.ts` |
| `hooks/`       | Hook dùng chung (`useXxx`)                                   |                                                 |
| `contexts/`    | React context ít thay đổi (theme)                            |                                                 |
| `stores/`      | State toàn cục bằng Zustand                                  | `xxxStore.ts`                                   |
| `services/`    | Hạ tầng gọi mạng (httpClient)                                |                                                 |
| `constants/`   | Hằng số: route path, storage key                             | `UPPER_SNAKE_CASE`                              |
| `types/`       | Kiểu dùng chung (envelope, User)                             |                                                 |
| `utils/`       | Hàm thuần, không side effect                                 |                                                 |
| `styles/`      | `variables.css` (CSS variables, theme), `global.css`         |                                                 |

Import dùng alias `@/` (trỏ tới `src/`), ví dụ `import { Button } from '@/components'`.

### Backend (`backend/`)

| Thư mục                 | Quy ước                                                                  |
| ----------------------- | ------------------------------------------------------------------------ |
| `cmd/<app>/main.go`     | Chỉ wiring: config → logger → db → migrate → router → server            |
| `internal/<layer>/`     | Mỗi nghiệp vụ một file theo lớp: `user_handler.go`, `user_service.go`, `user_repository.go` |
| `migrations/`           | `NNNNNN_mo_ta.up.sql` / `.down.sql`, tăng dần, không sửa file đã áp dụng |
| `*_test.go`             | Unit test đặt cạnh code; integration test trong `tests/` với build tag `integration` |
| `docs/openapi.yaml`     | Cập nhật cùng lúc khi thêm/sửa endpoint                                 |

## 5. Thêm một module mới end-to-end

Ví dụ: module **products** (CRUD sản phẩm).

### Bước 1 — Database

Tạo migration mới trong `backend/migrations/`:

```sql
-- 000002_create_products_table.up.sql
CREATE TABLE IF NOT EXISTS products (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    price       NUMERIC(12, 2) NOT NULL DEFAULT 0,
    created_by  BIGINT NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_products_created_at ON products (created_at);

-- 000002_create_products_table.down.sql
DROP TABLE IF EXISTS products;
```

Migration được embed tự động (`//go:embed *.sql`) và chạy khi backend khởi động.
Nếu cần dữ liệu mẫu: thêm `database/seeds/002_products.sql` (idempotent).

### Bước 2 — Backend

1. `internal/models/product.go` — struct `Product` (tag `json`), DTO `CreateProductRequest`
   với tag `binding:"required,..."`.
2. `internal/repositories/product_repository.go` — interface `ProductRepository` + `postgresProductRepository`
   dùng `pgxpool`; map `pgx.ErrNoRows` → `ErrNotFound`, `23505` → `ErrConflict`.
3. `internal/services/product_service.go` — interface `ProductService` + implementation, trả `utils.AppError`.
4. `internal/handlers/product_handler.go` — bind/validate, gọi service, trả `utils.OK / Created / Paginated / Error`.
5. `internal/routes` — đăng ký nhóm `/api/v1/products` với middleware `Auth` (và `RequireRole` nếu cần).
6. Wiring trong `cmd/server/main.go` (hoặc struct deps của routes): repo → service → handler.
7. Test: unit test handler với fake repository (`httptest`), integration test trong `tests/`.
8. Cập nhật `backend/docs/openapi.yaml` và [docs/api.md](api.md).

### Bước 3 — Frontend

1. `src/modules/products/types.ts` — kiểu `Product`, `CreateProductPayload` khớp JSON backend.
2. `src/modules/products/api.ts` — hàm gọi `httpClient` (`listProducts`, `createProduct`...).
3. `src/modules/products/hooks.ts` — hook `useProducts` quản lý loading/error/data.
4. `src/modules/products/pages/ProductsListPage.tsx` + `index.ts` barrel.
5. Thêm path vào `src/constants/routes.ts`, khai báo route lazy trong `src/routes/router.tsx`
   bên trong `ProtectedRoute` + `MainLayout`, thêm mục menu ở Sidebar.

### Bước 4 — Kiểm tra

```bash
cd backend && make test
cd frontend && npm run lint && npm run typecheck && npm run build
docker compose up -d --build   # kiểm thử toàn stack
```

## 6. Nguyên tắc chung

- **Hợp đồng API là nguồn chuẩn**: mọi response theo envelope `{success, data, meta?}` / `{success, error}`.
- **Không lộ thông tin nhạy cảm**: không trả `password_hash`, lỗi 500 chỉ trả thông báo chung, chi tiết ghi log kèm `request_id`.
- **Cấu hình qua biến môi trường** (12-factor); secret không commit (`.env` bị gitignore).
- **Schema chỉ thay đổi qua migration** trong `backend/migrations/`.
