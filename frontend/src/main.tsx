import '@/styles/global.css';

import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App } from '@/App';
import { ROUTES } from '@/constants';
import { router } from '@/routes';
import { setUnauthorizedHandler } from '@/services';
import type { RedirectState } from '@/utils';

// Khi API trả 401 (token hết hạn/không hợp lệ): httpClient đã logout,
// ở đây điều hướng SPA về /login và ghi nhớ trang hiện tại để quay lại sau.
setUnauthorizedHandler(() => {
  const { location } = router.state;
  if (location.pathname === ROUTES.LOGIN) return;
  const state: RedirectState = { from: location };
  void router.navigate(ROUTES.LOGIN, { replace: true, state });
});

const container = document.getElementById('root');
if (!container) {
  throw new Error('Không tìm thấy phần tử #root trong index.html');
}

createRoot(container).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
