import { ROUTES } from '@/constants';

/** State được truyền khi chuyển hướng về trang đăng nhập. */
export interface RedirectState {
  from?: {
    pathname: string;
    search?: string;
    hash?: string;
  };
}

/**
 * Lấy đường dẫn cần quay lại sau khi đăng nhập từ location.state.
 * Chỉ chấp nhận đường dẫn nội bộ để tránh open redirect.
 */
export function getRedirectPath(state: unknown, fallback: string = ROUTES.DASHBOARD): string {
  const from = (state as RedirectState | null | undefined)?.from;
  if (!from || typeof from.pathname !== 'string' || !from.pathname.startsWith('/')) {
    return fallback;
  }
  if (from.pathname === ROUTES.LOGIN || from.pathname === ROUTES.REGISTER) {
    return fallback;
  }
  return `${from.pathname}${from.search ?? ''}${from.hash ?? ''}`;
}
