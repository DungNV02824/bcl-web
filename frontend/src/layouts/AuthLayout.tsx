import { Suspense } from 'react';
import { Outlet } from 'react-router-dom';

import { logoUrl } from '@/assets';
import { PageLoader, ThemeToggle } from '@/components';
import { APP_CONFIG } from '@/constants';

/** Layout cho trang đăng nhập/đăng ký: khung căn giữa. */
export function AuthLayout() {
  return (
    <div className="auth-layout">
      <div className="auth-layout__theme">
        <ThemeToggle />
      </div>
      <div className="auth-layout__panel">
        <div className="auth-layout__brand">
          <img src={logoUrl} alt="" width={40} height={40} />
          <span>{APP_CONFIG.name}</span>
        </div>
        <Suspense fallback={<PageLoader />}>
          <Outlet />
        </Suspense>
      </div>
    </div>
  );
}
