import { isRouteErrorResponse, Link, useRouteError } from 'react-router-dom';

import { ROUTES } from '@/constants';

/**
 * errorElement của router: hiển thị khi loader/render của route ném lỗi,
 * hoặc khi tải chunk lazy thất bại (thường do vừa deploy bản mới).
 */
export function RouteErrorBoundary() {
  const error = useRouteError();

  let title = 'Đã có lỗi xảy ra';
  let message = 'Vui lòng thử tải lại trang.';

  if (isRouteErrorResponse(error)) {
    title = `${error.status} ${error.statusText}`;
    message = typeof error.data === 'string' ? error.data : message;
  } else if (error instanceof Error && /dynamically imported module|chunk/i.test(error.message)) {
    title = 'Ứng dụng vừa được cập nhật';
    message = 'Vui lòng tải lại trang để dùng phiên bản mới nhất.';
  }

  if (import.meta.env.DEV) {
    console.error('[RouteError]', error);
  }

  return (
    <div className="status-page" role="alert">
      <h1 className="status-page__title">{title}</h1>
      <p className="status-page__message">{message}</p>
      <div className="status-page__actions">
        <button className="btn btn--primary btn--md" onClick={() => window.location.reload()}>
          Tải lại trang
        </button>
        <Link className="btn btn--secondary btn--md" to={ROUTES.HOME} reloadDocument>
          Về trang chủ
        </Link>
      </div>
    </div>
  );
}
