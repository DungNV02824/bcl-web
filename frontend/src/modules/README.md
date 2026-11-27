# modules/

Mỗi thư mục con là một **module nghiệp vụ** độc lập (feature-based), gom mọi thứ của một tính năng vào một chỗ:

```
modules/<tên-module>/
├── api.ts          # Gọi API qua `http` (services/httpClient), trả về dữ liệu đã unwrap
├── types.ts        # Kiểu request/response riêng của module
├── hooks.ts        # Hook dùng trong UI (useXxx), kết hợp api + store
├── components/     # (tuỳ chọn) Component chỉ dùng trong module
├── pages/          # (tuỳ chọn) Trang thuộc module, được router lazy-load
└── index.ts        # Public API của module — bên ngoài chỉ import từ '@/modules/<tên-module>'
```

Quy ước:

- Module **không** import chéo phần nội bộ của module khác; nếu cần dùng chung, chuyển lên `components/`, `hooks/`, `utils/`, `types/`.
- Kiểu dữ liệu dùng chung nhiều nơi (ví dụ `User`) đặt ở `src/types/`.
- Router import trực tiếp file trang (`modules/xxx/pages/XxxPage`) qua `React.lazy` để tách chunk khi build.

Các bước thêm module mới: xem `docs/architecture.md` ở thư mục gốc dự án.
