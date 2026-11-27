import { type ReactNode } from 'react';
import { Navigate, Outlet, useLocation } from 'react-router-dom';

import { useAuth } from '@/hooks';
import { getRedirectPath } from '@/utils';

/** Chỉ dành cho khách (chưa đăng nhập), ví dụ /login, /register. Đã đăng nhập thì chuyển đi. */
export function GuestRoute({ children }: { children?: ReactNode }) {
  const { isAuthenticated } = useAuth();
  const location = useLocation();

  if (isAuthenticated) {
    return <Navigate to={getRedirectPath(location.state)} replace />;
  }

  return children ?? <Outlet />;
}
