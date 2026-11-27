// Barrel cho các trang dùng chung. Router lazy-load từng file trang
// (không qua barrel này) để Vite tách mỗi trang thành một chunk riêng.
export * from './DashboardPage';
export * from './ForbiddenPage';
export * from './LoginPage';
export * from './NotFoundPage';
export * from './RegisterPage';
