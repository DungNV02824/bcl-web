import { Suspense } from 'react';
import { Outlet } from 'react-router-dom';

import { PageLoader } from '@/components';

/** Route gốc: bọc Suspense cho các trang lazy không nằm trong layout nào (ví dụ 404). */
export function RootLayout() {
  return (
    <Suspense fallback={<PageLoader />}>
      <Outlet />
    </Suspense>
  );
}
