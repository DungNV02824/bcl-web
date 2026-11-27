import { Link, useNavigate } from 'react-router-dom';

import { ROUTES } from '@/constants';
import { RegisterForm } from '@/modules/auth';

export function RegisterPage() {
  const navigate = useNavigate();

  return (
    <div className="auth-card">
      <h1 className="auth-card__title">Tạo tài khoản</h1>
      <p className="auth-card__subtitle">Điền thông tin bên dưới để bắt đầu.</p>

      <RegisterForm onSuccess={() => navigate(ROUTES.DASHBOARD, { replace: true })} />

      <p className="auth-card__footer">
        Đã có tài khoản? <Link to={ROUTES.LOGIN}>Đăng nhập</Link>
      </p>
    </div>
  );
}
