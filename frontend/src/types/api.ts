/**
 * Kiểu dữ liệu cho response envelope của backend (xem docs/api.md).
 *
 *   success: { success: true,  data, meta? }
 *   error:   { success: false, error: { code, message, details? } }
 */

/** Mã lỗi do backend trả về. */
export type ApiErrorCode =
  | 'VALIDATION_ERROR'
  | 'UNAUTHORIZED'
  | 'FORBIDDEN'
  | 'NOT_FOUND'
  | 'CONFLICT'
  | 'INTERNAL_ERROR'
  | 'BAD_REQUEST';

/** Mã lỗi phát sinh phía client (không đến được backend hoặc response không hợp lệ). */
export type ClientErrorCode = 'NETWORK_ERROR' | 'TIMEOUT' | 'REQUEST_CANCELED' | 'UNKNOWN_ERROR';

export type ErrorCode = ApiErrorCode | ClientErrorCode;

export interface PaginationMeta {
  page: number;
  page_size: number;
  total: number;
}

export interface ApiSuccessResponse<T> {
  success: true;
  data: T;
  meta?: PaginationMeta;
}

export interface ApiErrorBody {
  code: ApiErrorCode;
  message: string;
  details?: unknown;
}

export interface ApiErrorResponse {
  success: false;
  error: ApiErrorBody;
}

export type ApiResponse<T> = ApiSuccessResponse<T> | ApiErrorResponse;

/** Kết quả đã "unwrap" của một endpoint phân trang. */
export interface PaginatedResult<T> {
  items: T[];
  meta: PaginationMeta;
}

/** Tham số query phân trang chuẩn. */
export interface PaginationParams {
  page?: number;
  page_size?: number;
}
