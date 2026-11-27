import { lazy } from 'react';
import { createBrowserRouter, Navigate } from 'react-router-dom';

import { ROUTES } from '@/constants';
import { AuthLayout, MainLayout } from '@/layouts';

import { GuestRoute } from './GuestRoute';
import { ProtectedRoute } from './ProtectedRoute';
import { RootLayout } from './RootLayout';
import { RouteErrorBoundary } from './RouteErrorBoundary';

// Lazy-load từng trang -> mỗi trang là một chunk riêng khi build.
const LoginPage = lazy(() => import('@/pages/LoginPage').then((m) => ({ default: m.LoginPage })));
const RegisterPage = lazy(() =>
  import('@/pages/RegisterPage').then((m) => ({ default: m.RegisterPage })),
);
const DashboardPage = lazy(() =>
  import('@/pages/DashboardPage').then((m) => ({ default: m.DashboardPage })),
);
const NotFoundPage = lazy(() =>
  import('@/pages/NotFoundPage').then((m) => ({ default: m.NotFoundPage })),
);
const UsersListPage = lazy(() =>
  import('@/modules/users/pages/UsersListPage').then((m) => ({ default: m.UsersListPage })),
);

export const router = createBrowserRouter(
  [
    {
      element: <RootLayout />,
      errorElement: <RouteErrorBoundary />,
      children: [
        // Trang dành cho khách
        {
          element: <GuestRoute />,
          children: [
            {
              element: <AuthLayout />,
              children: [
                { path: ROUTES.LOGIN, element: <LoginPage /> },
                { path: ROUTES.REGISTER, element: <RegisterPage /> },
              ],
            },
          ],
        },

        // Trang yêu cầu đăng nhập
        {
          element: <ProtectedRoute />,
          children: [
            {
              element: <MainLayout />,
              children: [
                { path: ROUTES.HOME, element: <Navigate to={ROUTES.DASHBOARD} replace /> },
                { path: ROUTES.DASHBOARD, element: <DashboardPage /> },

                // Chỉ admin
                {
                  element: <ProtectedRoute roles={['admin']} />,
                  children: [{ path: ROUTES.USERS, element: <UsersListPage /> }],
                },
              ],
            },
          ],
        },

        { path: '*', element: <NotFoundPage /> },
      ],
    },
  ],
  {
    future: {
      v7_relativeSplatPath: true,
      v7_fetcherPersist: true,
      v7_normalizeFormMethod: true,
      v7_partialHydration: true,
      v7_skipActionErrorRevalidation: true,
    },
  },
);
