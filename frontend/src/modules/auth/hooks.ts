import { useCallback, useEffect } from 'react';

import { useMutation } from '@/hooks';
import { useAuthStore } from '@/stores';

import { authApi } from './api';
import type { AuthResponse, LoginPayload, RegisterPayload } from './types';

function useSaveSession() {
  const setSession = useAuthStore((state) => state.setSession);
  return useCallback(
    (response: AuthResponse) => {
      setSession({
        accessToken: response.access_token,
        user: response.user,
        expiresIn: response.expires_in,
      });
      return response.user;
    },
    [setSession],
  );
}

/** Đăng nhập và lưu phiên vào authStore. `login()` trả về user hoặc null nếu lỗi. */
export function useLogin() {
  const saveSession = useSaveSession();
  const loginFn = useCallback(
    async (payload: LoginPayload) => saveSession(await authApi.login(payload)),
    [saveSession],
  );
  const { mutate, loading, error, reset } = useMutation(loginFn);
  return { login: mutate, loading, error, reset };
}

/** Đăng ký tài khoản mới và đăng nhập luôn. `register()` trả về user hoặc null nếu lỗi. */
export function useRegister() {
  const saveSession = useSaveSession();
  const registerFn = useCallback(
    async (payload: RegisterPayload) => saveSession(await authApi.register(payload)),
    [saveSession],
  );
  const { mutate, loading, error, reset } = useMutation(registerFn);
  return { register: mutate, loading, error, reset };
}

/**
 * Đồng bộ thông tin user hiện tại (GET /auth/me) khi có token,
 * để cập nhật thay đổi như role/họ tên. Lỗi 401 được httpClient xử lý chung.
 */
export function useSyncCurrentUser() {
  const token = useAuthStore((state) => state.token);
  const setUser = useAuthStore((state) => state.setUser);

  useEffect(() => {
    if (!token) return;
    const controller = new AbortController();

    authApi
      .me(controller.signal)
      .then(setUser)
      .catch(() => {
        // Bỏ qua: giữ thông tin user đã lưu; 401 sẽ tự logout qua interceptor.
      });

    return () => controller.abort();
  }, [token, setUser]);
}

/** setTimeout chỉ hỗ trợ tối đa ~24,8 ngày (2^31 - 1 ms). */
const MAX_TIMEOUT_MS = 2_147_483_647;

/**
 * Tự đăng xuất đúng thời điểm token hết hạn (theo `expires_in` của API).
 * Sau khi logout, ProtectedRoute sẽ chuyển về /login và ghi nhớ trang hiện tại.
 */
export function useSessionExpiry() {
  const expiresAt = useAuthStore((state) => state.expiresAt);
  const logout = useAuthStore((state) => state.logout);

  useEffect(() => {
    if (expiresAt === null) return;

    let timer: number | undefined;
    const schedule = () => {
      const remaining = expiresAt - Date.now();
      if (remaining <= 0) {
        logout();
        return;
      }
      timer = window.setTimeout(schedule, Math.min(remaining, MAX_TIMEOUT_MS));
    };
    schedule();

    return () => window.clearTimeout(timer);
  }, [expiresAt, logout]);
}
