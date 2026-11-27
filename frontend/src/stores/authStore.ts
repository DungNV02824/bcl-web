import { create } from 'zustand';
import { createJSONStorage, persist } from 'zustand/middleware';

import { STORAGE_KEYS } from '@/constants';
import type { User } from '@/types';

interface SessionPayload {
  accessToken: string;
  user: User;
  /** Thời gian sống của token (giây), lấy từ `expires_in` của API. */
  expiresIn: number;
}

interface AuthData {
  token: string | null;
  user: User | null;
  /** Thời điểm token hết hạn (epoch ms). */
  expiresAt: number | null;
}

interface AuthActions {
  setSession: (payload: SessionPayload) => void;
  setUser: (user: User) => void;
  logout: () => void;
}

export type AuthState = AuthData & AuthActions;

const initialData: AuthData = {
  token: null,
  user: null,
  expiresAt: null,
};

export function isSessionExpired(expiresAt: number | null): boolean {
  return expiresAt !== null && expiresAt <= Date.now();
}

/** Đã đăng nhập khi có token + user và token chưa hết hạn. */
export const selectIsAuthenticated = (state: AuthData): boolean =>
  Boolean(state.token && state.user) && !isSessionExpired(state.expiresAt);

/**
 * Store xác thực: lưu token + user vào localStorage (zustand persist)
 * để giữ đăng nhập sau khi tải lại trang.
 */
export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      ...initialData,

      setSession: ({ accessToken, user, expiresIn }) =>
        set({
          token: accessToken,
          user,
          expiresAt: Date.now() + expiresIn * 1000,
        }),

      setUser: (user) => set({ user }),

      logout: () => set(initialData),
    }),
    {
      name: STORAGE_KEYS.AUTH,
      version: 1,
      storage: createJSONStorage(() => localStorage),
      partialize: ({ token, user, expiresAt }): AuthData => ({ token, user, expiresAt }),
      // Xóa phiên đã hết hạn ngay khi khôi phục từ localStorage.
      onRehydrateStorage: () => (state) => {
        // Dữ liệu lưu không đầy đủ (thiếu user) cũng coi như phiên không hợp lệ.
        if (state?.token && (!state.user || isSessionExpired(state.expiresAt))) {
          state.logout();
        }
      },
    },
  ),
);
