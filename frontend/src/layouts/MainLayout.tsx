import { Suspense, useCallback, useState } from 'react';
import { Outlet, useLocation } from 'react-router-dom';

import { ErrorBoundary, PageLoader } from '@/components';
import { useSessionExpiry, useSyncCurrentUser } from '@/modules/auth';
import { cn } from '@/utils';

import { Header } from './Header';
import { Sidebar } from './Sidebar';

/** Layout cho các trang sau đăng nhập: Sidebar + Header + nội dung. */
export function MainLayout() {
  const location = useLocation();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const closeSidebar = useCallback(() => setSidebarOpen(false), []);
  const toggleSidebar = useCallback(() => setSidebarOpen((open) => !open), []);

  useSyncCurrentUser();
  useSessionExpiry();

  return (
    <div className="main-layout">
      <Sidebar open={sidebarOpen} onNavigate={closeSidebar} />
      <div
        className={cn('sidebar-backdrop', sidebarOpen && 'is-visible')}
        onClick={closeSidebar}
        aria-hidden="true"
      />

      <div className="main-layout__body">
        <Header onToggleSidebar={toggleSidebar} />
        <main className="main-layout__content">
          {/* key theo pathname: chuyển trang sẽ reset trạng thái lỗi */}
          <ErrorBoundary key={location.pathname}>
            <Suspense fallback={<PageLoader />}>
              <Outlet />
            </Suspense>
          </ErrorBoundary>
        </main>
      </div>
    </div>
  );
}
