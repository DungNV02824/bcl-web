import axios from 'axios';

import type { ApiErrorResponse, ErrorCode } from '@/types';

const DEFAULT_MESSAGES: Record<ErrorCode, string> = {
  VALIDATION_ERROR: 'Dữ liệu không hợp lệ',
  UNAUTHORIZED: 'Phiên đăng nhập không hợp lệ hoặc đã hết hạn',
  FORBIDDEN: 'Bạn không có quyền thực hiện thao tác này',
  NOT_FOUND: 'Không tìm thấy dữ liệu',
  CONFLICT: 'Dữ liệu đã tồn tại',
  INTERNAL_ERROR: 'Đã có lỗi xảy ra phía máy chủ',
  BAD_REQUEST: 'Yêu cầu không hợp lệ',
  NETWORK_ERROR: 'Không thể kết nối tới máy chủ. Vui lòng kiểm tra kết nối mạng',
  TIMEOUT: 'Máy chủ phản hồi quá lâu. Vui lòng thử lại',
  REQUEST_CANCELED: 'Yêu cầu đã bị hủy',
  UNKNOWN_ERROR: 'Đã có lỗi không xác định xảy ra',
};

const STATUS_TO_CODE: Record<number, ErrorCode> = {
  400: 'BAD_REQUEST',
  401: 'UNAUTHORIZED',
  403: 'FORBIDDEN',
  404: 'NOT_FOUND',
  409: 'CONFLICT',
  422: 'VALIDATION_ERROR',
};

interface ApiErrorInit {
  code: ErrorCode;
  message?: string;
  status?: number;
  details?: unknown;
  cause?: unknown;
}

function isApiErrorResponse(value: unknown): value is ApiErrorResponse {
  if (typeof value !== 'object' || value === null) return false;
  const body = value as Partial<ApiErrorResponse>;
  return body.success === false && typeof body.error?.code === 'string';
}

/** Lỗi chuẩn hóa cho mọi request tới API. UI chỉ cần làm việc với kiểu này. */
export class ApiError extends Error {
  readonly code: ErrorCode;
  /** HTTP status; 0 nếu không nhận được response (lỗi mạng, timeout, hủy). */
  readonly status: number;
  readonly details?: unknown;

  constructor({ code, message, status = 0, details, cause }: ApiErrorInit) {
    super(message || DEFAULT_MESSAGES[code], { cause });
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.details = details;
  }

  /**
   * Lỗi theo từng field (khi code = VALIDATION_ERROR).
   * Backend trả `details` dạng map { field: message }.
   */
  get fieldErrors(): Record<string, string> {
    if (typeof this.details !== 'object' || this.details === null || Array.isArray(this.details)) {
      return {};
    }
    const result: Record<string, string> = {};
    for (const [field, message] of Object.entries(this.details)) {
      if (typeof message === 'string') result[field] = message;
    }
    return result;
  }

  get isUnauthorized(): boolean {
    return this.status === 401 || this.code === 'UNAUTHORIZED';
  }

  get isCanceled(): boolean {
    return this.code === 'REQUEST_CANCELED';
  }

  /** Chuyển một lỗi bất kỳ (AxiosError, Error, ...) thành ApiError. */
  static fromUnknown(error: unknown): ApiError {
    if (error instanceof ApiError) return error;

    if (axios.isCancel(error)) {
      return new ApiError({ code: 'REQUEST_CANCELED', cause: error });
    }

    if (axios.isAxiosError(error)) {
      const { response } = error;

      if (!response) {
        const isTimeout = error.code === 'ECONNABORTED' || error.code === 'ETIMEDOUT';
        return new ApiError({ code: isTimeout ? 'TIMEOUT' : 'NETWORK_ERROR', cause: error });
      }

      if (isApiErrorResponse(response.data)) {
        const { code, message, details } = response.data.error;
        return new ApiError({ code, message, details, status: response.status, cause: error });
      }

      const code =
        STATUS_TO_CODE[response.status] ??
        (response.status >= 500 ? 'INTERNAL_ERROR' : 'UNKNOWN_ERROR');
      return new ApiError({ code, status: response.status, cause: error });
    }

    return new ApiError({
      code: 'UNKNOWN_ERROR',
      message: error instanceof Error ? error.message : undefined,
      cause: error,
    });
  }
}

/** Lấy thông điệp lỗi thân thiện để hiển thị cho người dùng. */
export function getErrorMessage(error: unknown): string {
  return ApiError.fromUnknown(error).message;
}
