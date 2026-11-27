import { useCallback } from 'react';

import { selectIsAuthenticated, useAuthStore } from '@/stores';
import type { UserRole } from '@/types';

/** Truy cập trạng thái đăng nhập hiện tại từ component. */
export function useAuth() {
  const token = useAuthStore((state) => state.token);
  const user = useAuthStore((state) => state.user);
  const isAuthenticated = useAuthStore(selectIsAuthenticated);
  const logout = useAuthStore((state) => state.logout);

  const hasRole = useCallback(
    (...roles: UserRole[]) => (user ? roles.includes(user.role) : false),
    [user],
  );

  return {
    token,
    user,
    isAuthenticated,
    isAdmin: user?.role === 'admin',
    hasRole,
    logout,
  };
}
