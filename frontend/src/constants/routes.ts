/** Đường dẫn các trang trong ứng dụng. Luôn dùng hằng số này thay vì viết chuỗi trực tiếp. */
export const ROUTES = {
  HOME: '/',
  LOGIN: '/login',
  REGISTER: '/register',
  DASHBOARD: '/dashboard',
  USERS: '/users',
} as const;

export type RoutePath = (typeof ROUTES)[keyof typeof ROUTES];
