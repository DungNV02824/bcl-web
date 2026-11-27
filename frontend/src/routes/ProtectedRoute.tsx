import { type ReactNode } from 'react';
import { Navigate, Outlet, useLocation } from 'react-router-dom';

import { ROUTES } from '@/constants';
import { useAuth } from '@/hooks';
import { ForbiddenPage } from '@/pages/ForbiddenPage';
import type { UserRole } from '@/types';
import type { RedirectState } from '@/utils';

export interface ProtectedRouteProps {
  /** Nếu truyền, chỉ cho phép các role này truy cập. */
  roles?: UserRole[];
  children?: ReactNode;
}

/**
 * Chặn truy cập khi chưa đăng nhập (chuyển về /login, kèm trang cần quay lại),
 * hoặc khi không đủ quyền (hiển thị 403).
 */
export function ProtectedRoute({ roles, children }: ProtectedRouteProps) {
  const { isAuthenticated, hasRole } = useAuth();
  const location = useLocation();

  if (!isAuthenticated) {
    const state: RedirectState = { from: location };
    return <Navigate to={ROUTES.LOGIN} replace state={state} />;
  }

  if (roles && roles.length > 0 && !hasRole(...roles)) {
    return <ForbiddenPage />;
  }

  return children ?? <Outlet />;
}
