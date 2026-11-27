#!/usr/bin/env bash
# =============================================================================
# backup.sh — Sao lưu database bằng pg_dump (định dạng custom, đã nén).
#
# Cách dùng:
#   ./deploy/scripts/backup.sh
#   BACKUP_KEEP_DAYS=14 ./deploy/scripts/backup.sh   # xoá bản backup cũ hơn 14 ngày
#
# Kết quả: database/backups/bcl_web_YYYYmmdd_HHMMSS.dump
# Khôi phục: ./deploy/scripts/restore.sh <file.dump>
# =============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${ROOT_DIR}"

SERVICE="${DB_SERVICE:-postgres}"
BACKUP_DIR="${BACKUP_DIR:-database/backups}"
BACKUP_KEEP_DAYS="${BACKUP_KEEP_DAYS:-0}"   # 0 = không tự xoá

log() { printf '[backup] %s\n' "$*"; }
die() { printf '[backup] LỖI: %s\n' "$*" >&2; exit 1; }

command -v docker >/dev/null 2>&1 || die "không tìm thấy lệnh docker"

if [ -z "$(docker compose ps --status running -q "${SERVICE}" 2>/dev/null)" ]; then
  die "service '${SERVICE}' chưa chạy. Hãy chạy: docker compose up -d ${SERVICE}"
fi

mkdir -p "${BACKUP_DIR}"

timestamp="$(date +%Y%m%d_%H%M%S)"
db_name="$(docker compose exec -T "${SERVICE}" sh -c 'printf %s "$POSTGRES_DB"')"
out_file="${BACKUP_DIR}/${db_name}_${timestamp}.dump"
tmp_file="${out_file}.partial"

# Xoá file dở dang nếu bị lỗi / ngắt giữa chừng
trap 'rm -f "${tmp_file}"' EXIT

log "Đang sao lưu database '${db_name}' ..."
docker compose exec -T "${SERVICE}" \
  sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom --no-owner --no-acl' \
  > "${tmp_file}"

[ -s "${tmp_file}" ] || die "file backup rỗng"
mv "${tmp_file}" "${out_file}"
trap - EXIT

size="$(du -h "${out_file}" | cut -f1)"
log "Đã tạo ${out_file} (${size})"

if [ "${BACKUP_KEEP_DAYS}" -gt 0 ] 2>/dev/null; then
  log "Xoá các bản backup cũ hơn ${BACKUP_KEEP_DAYS} ngày ..."
  find "${BACKUP_DIR}" -maxdepth 1 -type f -name '*.dump' -mtime "+${BACKUP_KEEP_DAYS}" -print -delete
fi
