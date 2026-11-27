import type { User } from '@/types';

export interface LoginPayload {
  email: string;
  password: string;
}

export interface RegisterPayload {
  email: string;
  password: string;
  full_name: string;
}

/** Response của POST /auth/login và POST /auth/register. */
export interface AuthResponse {
  user: User;
  access_token: string;
  /** Thời gian sống của token (giây). */
  expires_in: number;
}
