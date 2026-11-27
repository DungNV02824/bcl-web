import { http } from '@/services';
import type { User } from '@/types';

import type { AuthResponse, LoginPayload, RegisterPayload } from './types';

export const authApi = {
  /** POST /auth/login */
  login(payload: LoginPayload): Promise<AuthResponse> {
    return http.post<AuthResponse, LoginPayload>('/auth/login', payload);
  },

  /** POST /auth/register -> 201 */
  register(payload: RegisterPayload): Promise<AuthResponse> {
    return http.post<AuthResponse, RegisterPayload>('/auth/register', payload);
  },

  /** GET /auth/me (cần Bearer token) */
  me(signal?: AbortSignal): Promise<User> {
    return http.get<User>('/auth/me', { signal });
  },
};
