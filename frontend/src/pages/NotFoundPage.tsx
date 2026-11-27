import { Link } from 'react-router-dom';

import { ROUTES } from '@/constants';

export function NotFoundPage() {
  return (
    <div className="status-page">
      <p className="status-page__code">404</p>
      <h1 className="status-page__title">Không tìm thấy trang</h1>
      <p className="status-page__message">Trang bạn tìm không tồn tại hoặc đã được di chuyển.</p>
      <Link className="btn btn--primary btn--md" to={ROUTES.HOME}>
        Về trang chủ
      </Link>
    </div>
  );
}
