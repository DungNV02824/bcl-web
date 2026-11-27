# syntax=docker/dockerfile:1
# =============================================================================
# Frontend (React + Vite) — multi-stage build -> nginx
# Build context: ./frontend   (xem docker-compose.yml)
#   docker build -f deploy/docker/frontend.Dockerfile frontend
# Cấu hình nginx (deploy/nginx/nginx.conf) nằm ngoài build context nên được
# mount vào container qua docker-compose thay vì COPY.
# =============================================================================

# ---------- Stage 1: build ----------
FROM node:22-alpine AS builder

WORKDIR /app

# Cài dependency trước để tận dụng cache layer
COPY package.json package-lock.json* ./
RUN --mount=type=cache,target=/root/.npm \
    if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; \
    else npm install --no-audit --no-fund; fi

COPY . .

# Biến VITE_* được "đóng băng" vào bundle tại thời điểm build.
# Biến môi trường của process được ưu tiên hơn file .env.production.
ARG VITE_API_BASE_URL=/api/v1
ARG VITE_APP_NAME="BCL Web"
ARG VITE_APP_ENV=production
ENV VITE_API_BASE_URL="${VITE_API_BASE_URL}" \
    VITE_APP_NAME="${VITE_APP_NAME}" \
    VITE_APP_ENV="${VITE_APP_ENV}"

RUN npm run build

# ---------- Stage 2: runtime ----------
FROM nginx:1.27-alpine

# Xoá trang mặc định của nginx
RUN rm -rf /usr/share/nginx/html/*

COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1/ >/dev/null 2>&1 || exit 1

CMD ["nginx", "-g", "daemon off;"]
