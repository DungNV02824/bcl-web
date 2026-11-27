#!/usr/bin/env bash
# =============================================================================
# seed.sh — Nạp dữ liệu seed vào PostgreSQL đang chạy trong docker compose.
#
# Cách dùng (chạy từ bất kỳ đâu trong repo):
#   ./deploy/scripts/seed.sh                                   # chạy mọi database/seeds/*.sql theo thứ tự tên
#   ./deploy/scripts/seed.sh database/seeds/001_admin_user.sql # chạy file chỉ định
#
# Yêu cầu: service "postgres" đang chạy và backend đã migrate (bảng đã tồn tại).
# =============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${ROOT_DIR}"

SERVICE="${DB_SERVICE:-postgres}"

log() { printf '[seed] %s\n' "$*"; }
die() { printf '[seed] LỖI: %s\n' "$*" >&2; exit 1; }

command -v docker >/dev/null 2>&1 || die "không tìm thấy lệnh docker"

if [ -z "$(docker compose ps --status running -q "${SERVICE}" 2>/dev/null)" ]; then
  die "service '${SERVICE}' chưa chạy. Hãy chạy: docker compose up -d ${SERVICE}"
fi

# Danh sách file cần chạy
if [ "$#" -gt 0 ]; then
  files=("$@")
else
  shopt -s nullglob
  files=(database/seeds/*.sql)
  shopt -u nullglob
fi

[ "${#files[@]}" -gt 0 ] || die "không có file seed nào trong database/seeds/"

for f in "${files[@]}"; do
  [ -f "${f}" ] || die "không tìm thấy file: ${f}"
  log "Đang chạy ${f} ..."
  # Biến POSTGRES_USER / POSTGRES_DB được đọc bên trong container
  docker compose exec -T "${SERVICE}" \
    sh -c 'psql -v ON_ERROR_STOP=1 -q -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "${f}"
done

log "Hoàn tất (${#files[@]} file)."
