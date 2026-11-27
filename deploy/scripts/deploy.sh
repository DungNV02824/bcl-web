#!/usr/bin/env bash
# =============================================================================
# deploy.sh — Cập nhật mã nguồn và triển khai lại toàn bộ stack trên server.
#
# Cách dùng (trên server, trong thư mục repo):
#   ./deploy/scripts/deploy.sh                 # pull nhánh hiện tại + build + up
#   BRANCH=main ./deploy/scripts/deploy.sh     # chuyển sang/kéo nhánh chỉ định
#   SKIP_PULL=1 ./deploy/scripts/deploy.sh     # không git pull, chỉ build + up
#   BACKUP_BEFORE_DEPLOY=1 ./deploy/scripts/deploy.sh   # backup DB trước khi deploy
#
# Yêu cầu: git, docker (kèm compose v2), file .env ở thư mục gốc cho production.
# =============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${ROOT_DIR}"

BRANCH="${BRANCH:-}"
SKIP_PULL="${SKIP_PULL:-0}"
BACKUP_BEFORE_DEPLOY="${BACKUP_BEFORE_DEPLOY:-0}"
HEALTH_URL="${HEALTH_URL:-http://localhost:${BACKEND_PORT:-8080}/api/v1/health}"
HEALTH_RETRIES="${HEALTH_RETRIES:-30}"

log() { printf '[deploy] %s\n' "$*"; }
die() { printf '[deploy] LỖI: %s\n' "$*" >&2; exit 1; }

command -v docker >/dev/null 2>&1 || die "không tìm thấy lệnh docker"
docker compose version >/dev/null 2>&1 || die "cần Docker Compose v2 (docker compose)"

if [ ! -f .env ]; then
  log "CẢNH BÁO: không có file .env ở thư mục gốc — dùng giá trị mặc định trong docker-compose.yml"
fi

# 1. Cập nhật mã nguồn
if [ "${SKIP_PULL}" != "1" ]; then
  command -v git >/dev/null 2>&1 || die "không tìm thấy lệnh git"
  git rev-parse --is-inside-work-tree >/dev/null 2>&1 || die "thư mục không phải git repository"
  if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
    die "có thay đổi chưa commit trong working tree — hãy xử lý trước khi deploy"
  fi
  if [ -n "${BRANCH}" ]; then
    log "Chuyển sang nhánh ${BRANCH} ..."
    git fetch --prune origin
    git checkout "${BRANCH}"
  fi
  log "git pull ..."
  git pull --ff-only
  log "Phiên bản: $(git log -1 --format='%h %s')"
fi

# 2. Backup trước khi deploy (tuỳ chọn, chỉ khi postgres đang chạy)
if [ "${BACKUP_BEFORE_DEPLOY}" = "1" ]; then
  if [ -n "$(docker compose ps --status running -q postgres 2>/dev/null)" ]; then
    "${SCRIPT_DIR}/backup.sh"
  else
    log "postgres chưa chạy — bỏ qua backup"
  fi
fi

# 3. Build & khởi động lại
log "docker compose up -d --build ..."
docker compose up -d --build --remove-orphans

# 4. Chờ backend healthy
if command -v curl >/dev/null 2>&1; then
  log "Kiểm tra health: ${HEALTH_URL}"
  ok=0
  for _ in $(seq 1 "${HEALTH_RETRIES}"); do
    if curl -fsS "${HEALTH_URL}" >/dev/null 2>&1; then
      ok=1
      break
    fi
    sleep 2
  done
  if [ "${ok}" -ne 1 ]; then
    docker compose ps
    die "backend không phản hồi health check. Xem log: docker compose logs --tail=100 backend"
  fi
  log "Backend healthy."
fi

# 5. Dọn image cũ không còn dùng
docker image prune -f >/dev/null 2>&1 || true

docker compose ps
log "Deploy hoàn tất."
