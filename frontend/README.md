# bcl-web / frontend

Ứng dụng web xây dựng bằng **Vite + React 18 + TypeScript (strict)**, react-router-dom v6, axios, zustand. Style dùng CSS thuần với CSS variables (không dùng Tailwind/UI lib).

## Chạy nhanh

```bash
npm install
npm run dev        # http://localhost:5173 — /api được proxy sang http://localhost:8080
```

Cần backend chạy ở cổng 8080 (xem `../backend`) để đăng nhập/gọi API. Tài khoản admin mẫu (sau khi seed): `admin@bcl.local` / `Admin@123`.

## Scripts

| Lệnh                   | Mô tả                                         |
| ---------------------- | --------------------------------------------- |
| `npm run dev`          | Dev server Vite (cổng 5173, có HMR)           |
| `npm run build`        | Kiểm tra kiểu (`tsc -b`) rồi build ra `dist/` |
| `npm run preview`      | Chạy thử bản build (cổng 4173, có proxy /api) |
| `npm run lint`         | ESLint (flat config)                          |
| `npm run typecheck`    | Kiểm tra kiểu TypeScript                      |
| `npm run format`       | Định dạng code bằng Prettier                  |
| `npm run format:check` | Kiểm tra định dạng (dùng cho CI)              |

## Biến môi trường

| Biến                | Mặc định  | Ghi chú                                    |
| ------------------- | --------- | ------------------------------------------ |
| `VITE_APP_NAME`     | `BCL Web` | Tên hiển thị                               |
| `VITE_API_BASE_URL` | `/api/v1` | Giữ nguyên ở mọi môi trường (proxy/nginx)  |
| `VITE_APP_ENV`      | theo file | `development` \| `staging` \| `production` |

- `.env.development`, `.env.production`: được commit, không chứa bí mật.
- `.env`: ghi đè cục bộ, **không** commit. Mẫu: `.env.example`.
- Biến `VITE_*` được nhúng vào bundle lúc build — tuyệt đối không đặt bí mật.

## Cấu trúc `src/`

```
src/
├── assets/       # Ảnh, logo được Vite xử lý (hash khi build)
├── components/   # UI dùng chung: Button, Input, Spinner, Alert, Card, Pagination, ErrorBoundary...
├── constants/    # ROUTES, STORAGE_KEYS, APP_CONFIG (đọc từ env)
├── contexts/     # ThemeContext + ThemeProvider + useTheme (sáng/tối)
├── hooks/        # useAuth, useDebounce, useAsync, useMutation
├── layouts/      # MainLayout (Sidebar + Header), AuthLayout
├── modules/      # Module nghiệp vụ: auth (api, types, hooks, forms), users (UsersListPage)
├── pages/        # LoginPage, RegisterPage, DashboardPage, NotFoundPage, ForbiddenPage
├── routes/       # router (lazy pages), AppRouter, ProtectedRoute, GuestRoute
├── services/     # httpClient (axios), ApiError, healthService
├── stores/       # authStore (zustand + persist: token + user)
├── styles/       # variables.css, global.css, components.css, layout.css
├── types/        # Kiểu envelope API, User
├── utils/        # cn, format ngày, validation, storage, navigation
├── App.tsx
└── main.tsx
```

Import tuyệt đối qua alias `@/` (trỏ tới `src/`), ví dụ `import { Button } from '@/components'`.

## Luồng gọi API

1. Module gọi `http.get/post...` (`services/httpClient.ts`) với đường dẫn tương đối, ví dụ `/auth/login`.
2. Interceptor tự gắn `Authorization: Bearer <token>` từ `authStore`.
3. Response envelope `{ success, data, meta }` được unwrap, trả về `data` (hoặc `{ items, meta }` khi phân trang).
4. Mọi lỗi được chuẩn hoá thành `ApiError` (`code`, `status`, `message`, `fieldErrors`).
5. Gặp 401 khi đang có phiên đăng nhập (hoặc token đã hết hạn phía client): tự logout và chuyển về `/login` (ghi nhớ trang đang xem để quay lại). `MainLayout` cũng tự logout đúng thời điểm token hết hạn.

Chi tiết kiến trúc và cách thêm module mới: xem `../docs/architecture.md`.
