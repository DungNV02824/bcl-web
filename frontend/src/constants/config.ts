/** Cấu hình ứng dụng đọc từ biến môi trường VITE_* tại thời điểm build. */
export const APP_CONFIG = {
  name: import.meta.env.VITE_APP_NAME || 'BCL Web',
  apiBaseUrl: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  env: import.meta.env.VITE_APP_ENV || 'development',
  isDev: import.meta.env.DEV,
} as const;

/** Timeout mặc định cho mỗi HTTP request (ms). */
export const HTTP_TIMEOUT_MS = 15_000;

export const DEFAULT_PAGE_SIZE = 20;
export const PAGE_SIZE_OPTIONS = [10, 20, 50] as const;

/** Khớp với ràng buộc password(min 8) của backend. */
export const PASSWORD_MIN_LENGTH = 8;
