#!/usr/bin/env bash
# =============================================================================
# restore.sh — Khôi phục database từ file backup.
#
# Cách dùng:
#   ./deploy/scripts/restore.sh database/backups/bcl_web_20250101_020000.dump
#   ./deploy/scripts/restore.sh backup.sql          # file SQL thuần
#   ./deploy/scripts/restore.sh backup.sql.gz       # file SQL nén gzip
#   ./deploy/scripts/restore.sh -y <file>           # bỏ qua bước xác nhận
#
# CẢNH BÁO: dữ liệu hiện tại của các đối tượng có trong bản backup sẽ bị
# ghi đè (pg_restore --clean --if-exists). Nên dừng backend trước khi restore:
#   docker compose stop backend
# =============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"

SERVICE="${DB_SERVICE:-postgres}"

log() { printf '[restore] %s\n' "$*"; }
die() { printf '[restore] LỖI: %s\n' "$*" >&2; exit 1; }
usage() { printf 'Cách dùng: %s [-y] <file.dump|file.sql|file.sql.gz>\n' "$0" >&2; exit 1; }

assume_yes=0
if [ "${1:-}" = "-y" ] || [ "${1:-}" = "--yes" ]; then
  assume_yes=1
  shift
fi
[ "$#" -eq 1 ] || usage

# Chuẩn hoá đường dẫn file trước khi đổi thư mục làm việc
input="$1"
[ -f "${input}" ] || die "không tìm thấy file: ${input}"
input="$(cd "$(dirname "${input}")" && pwd)/$(basename "${input}")"

cd "${ROOT_DIR}"
command -v docker >/dev/null 2>&1 || die "không tìm thấy lệnh docker"

if [ -z "$(docker compose ps --status running -q "${SERVICE}" 2>/dev/null)" ]; then
  die "service '${SERVICE}' chưa chạy. Hãy chạy: docker compose up -d ${SERVICE}"
fi

db_name="$(docker compose exec -T "${SERVICE}" sh -c 'printf %s "$POSTGRES_DB"')"

if [ "${assume_yes}" -ne 1 ]; then
  printf 'Khôi phục "%s" vào database "%s"? Dữ liệu hiện tại sẽ bị ghi đè. [y/N] ' \
    "$(basename "${input}")" "${db_name}"
  read -r answer
  case "${answer}" in
    y|Y|yes|YES) ;;
    *) log "Đã huỷ."; exit 0 ;;
  esac
fi

log "Đang khôi phục ${input} -> ${db_name} ..."
case "${input}" in
  *.dump)
    docker compose exec -T "${SERVICE}" \
      sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists --no-owner --no-acl --single-transaction' \
      < "${input}"
    ;;
  *.sql.gz)
    gzip -dc "${input}" | docker compose exec -T "${SERVICE}" \
      sh -c 'psql -v ON_ERROR_STOP=1 -q -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
    ;;
  *.sql)
    docker compose exec -T "${SERVICE}" \
      sh -c 'psql -v ON_ERROR_STOP=1 -q -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
      < "${input}"
    ;;
  *)
    die "định dạng không hỗ trợ (chỉ .dump, .sql, .sql.gz)"
    ;;
esac

log "Hoàn tất. Khởi động lại backend nếu đã dừng: docker compose start backend"
