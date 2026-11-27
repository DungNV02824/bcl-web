-- =============================================================================
-- Seed: 001_admin_user.sql
-- Mục đích : Tạo tài khoản quản trị mặc định cho môi trường dev/staging.
-- Tài khoản: admin@bcl.local / Admin@123  (role = admin)
-- Ghi chú  : - password_hash là bcrypt cost 10 của chuỗi "Admin@123".
--            - Script idempotent: chạy nhiều lần không tạo bản ghi trùng
--              (ON CONFLICT (email) DO NOTHING).
--            - BẮT BUỘC đổi mật khẩu hoặc xoá tài khoản này trên production.
-- Yêu cầu  : Bảng users đã được tạo bởi migration 000001 (backend tự chạy
--            khi AUTO_MIGRATE=true).
-- =============================================================================

BEGIN;

INSERT INTO users (email, password_hash, full_name, role)
VALUES (
    'admin@bcl.local',
    '$2a$10$9cXJOClOBatVVfg6hfhsVuT9acpYxAf4faDFyowUWU1nycIZXsrkW',
    'Quản trị viên',
    'admin'
)
ON CONFLICT (email) DO NOTHING;

COMMIT;
