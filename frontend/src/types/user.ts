export type UserRole = 'admin' | 'user';

/** User trả về từ API (không bao giờ chứa password_hash). */
export interface User {
  id: number;
  email: string;
  full_name: string;
  role: UserRole;
  /** RFC3339 */
  created_at: string;
  /** RFC3339 */
  updated_at: string;
}
