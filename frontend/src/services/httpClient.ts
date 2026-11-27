import axios, { type AxiosRequestConfig, type AxiosResponse } from 'axios';

import { APP_CONFIG, HTTP_TIMEOUT_MS, ROUTES } from '@/constants';
import { isSessionExpired, useAuthStore } from '@/stores';
import type { ApiResponse, PaginatedResult } from '@/types';

import { ApiError } from './apiError';

/**
 * Axios instance dùng chung cho toàn bộ ứng dụng.
 * - baseURL lấy từ VITE_API_BASE_URL (mặc định /api/v1)
 * - Tự gắn header Authorization: Bearer <token>
 * - Chuẩn hóa mọi lỗi thành ApiError
 * - Gặp 401 với request đã đăng nhập: logout + chuyển về /login
 */
export const httpClient = axios.create({
  baseURL: APP_CONFIG.apiBaseUrl,
  timeout: HTTP_TIMEOUT_MS,
  headers: {
    'Content-Type': 'application/json',
    Accept: 'application/json',
  },
});

// ---------------------------------------------------------------------------
// Xử lý khi phiên đăng nhập không còn hợp lệ (401)
// ---------------------------------------------------------------------------

type UnauthorizedHandler = () => void;

/** Mặc định reload về trang login; main.tsx đăng ký handler dùng router để điều hướng SPA. */
let unauthorizedHandler: UnauthorizedHandler = () => {
  if (window.location.pathname !== ROUTES.LOGIN) {
    window.location.assign(ROUTES.LOGIN);
  }
};

export function setUnauthorizedHandler(handler: UnauthorizedHandler): void {
  unauthorizedHandler = handler;
}

function handleUnauthorized(): void {
  useAuthStore.getState().logout();
  unauthorizedHandler();
}

// ---------------------------------------------------------------------------
// Interceptors
// ---------------------------------------------------------------------------

httpClient.interceptors.request.use((config) => {
  const { token, expiresAt } = useAuthStore.getState();
  if (!token) return config;

  // Token đã hết hạn phía client: không gửi request vô ích, xử lý như 401 luôn.
  if (isSessionExpired(expiresAt)) {
    handleUnauthorized();
    throw new ApiError({ code: 'UNAUTHORIZED', status: 401 });
  }

  config.headers.set('Authorization', `Bearer ${token}`);
  return config;
});

httpClient.interceptors.response.use(
  (response) => response,
  (error: unknown) => {
    const apiError = ApiError.fromUnknown(error);

    // Chỉ logout khi đang có phiên đăng nhập. 401 từ /auth/login (sai mật khẩu)
    // xảy ra khi chưa có token nên chỉ trả lỗi về cho form xử lý.
    // Khi nhiều request song song cùng nhận 401, chỉ request đầu tiên kích hoạt logout.
    if (apiError.status === 401 && useAuthStore.getState().token) {
      handleUnauthorized();
    }

    return Promise.reject(apiError);
  },
);

// ---------------------------------------------------------------------------
// Helpers: unwrap envelope { success, data, meta }
// ---------------------------------------------------------------------------

function unwrap<T>(response: AxiosResponse<ApiResponse<T>>): T {
  // 204 No Content: không có envelope.
  if (response.status === 204) return undefined as T;

  const body = response.data;
  if (!body || body.success !== true) {
    throw new ApiError({
      code: 'UNKNOWN_ERROR',
      message: 'Phản hồi từ máy chủ không đúng định dạng',
      status: response.status,
    });
  }
  return body.data;
}

function unwrapPaginated<T>(response: AxiosResponse<ApiResponse<T[]>>): PaginatedResult<T> {
  const items = unwrap(response);
  const body = response.data as Extract<ApiResponse<T[]>, { success: true }>;
  return {
    items: Array.isArray(items) ? items : [],
    meta: body.meta ?? { page: 1, page_size: items.length, total: items.length },
  };
}

/**
 * API client đã unwrap envelope: trả trực tiếp `data` (hoặc `{ items, meta }` với phân trang).
 * Lỗi luôn là ApiError.
 */
export const http = {
  async get<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return unwrap(await httpClient.get<ApiResponse<T>>(url, config));
  },

  async getPaginated<T>(url: string, config?: AxiosRequestConfig): Promise<PaginatedResult<T>> {
    return unwrapPaginated(await httpClient.get<ApiResponse<T[]>>(url, config));
  },

  async post<T, B = unknown>(url: string, body?: B, config?: AxiosRequestConfig): Promise<T> {
    return unwrap(await httpClient.post<ApiResponse<T>>(url, body, config));
  },

  async put<T, B = unknown>(url: string, body?: B, config?: AxiosRequestConfig): Promise<T> {
    return unwrap(await httpClient.put<ApiResponse<T>>(url, body, config));
  },

  async patch<T, B = unknown>(url: string, body?: B, config?: AxiosRequestConfig): Promise<T> {
    return unwrap(await httpClient.patch<ApiResponse<T>>(url, body, config));
  },

  async delete<T = void>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return unwrap(await httpClient.delete<ApiResponse<T>>(url, config));
  },
};
