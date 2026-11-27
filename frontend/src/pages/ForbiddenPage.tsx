import { Link } from 'react-router-dom';

import { ROUTES } from '@/constants';

/** Hiển thị khi user đã đăng nhập nhưng không đủ quyền (role) truy cập trang. */
export function ForbiddenPage() {
  return (
    <div className="status-page status-page--inline">
      <p className="status-page__code">403</p>
      <h1 className="status-page__title">Không có quyền truy cập</h1>
      <p className="status-page__message">
        Tài khoản của bạn không có quyền xem trang này. Liên hệ quản trị viên nếu cần hỗ trợ.
      </p>
      <Link className="btn btn--secondary btn--md" to={ROUTES.DASHBOARD}>
        Về trang tổng quan
      </Link>
    </div>
  );
}
