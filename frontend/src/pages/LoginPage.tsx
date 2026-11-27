import { Link, useLocation, useNavigate } from 'react-router-dom';

import { ROUTES } from '@/constants';
import { LoginForm } from '@/modules/auth';
import { getRedirectPath } from '@/utils';

export function LoginPage() {
  const navigate = useNavigate();
  const location = useLocation();

  const handleSuccess = () => {
    navigate(getRedirectPath(location.state), { replace: true });
  };

  return (
    <div className="auth-card">
      <h1 className="auth-card__title">Đăng nhập</h1>
      <p className="auth-card__subtitle">Chào mừng trở lại! Vui lòng đăng nhập để tiếp tục.</p>

      <LoginForm onSuccess={handleSuccess} />

      <p className="auth-card__footer">
        Chưa có tài khoản? <Link to={ROUTES.REGISTER}>Đăng ký ngay</Link>
      </p>
    </div>
  );
}
