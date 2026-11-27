import { useNavigate } from 'react-router-dom';

import { Badge, Button, Icon, ThemeToggle } from '@/components';
import { ROUTES } from '@/constants';
import { useAuth } from '@/hooks';
import { getInitials } from '@/utils';

export interface HeaderProps {
  onToggleSidebar: () => void;
}

export function Header({ onToggleSidebar }: HeaderProps) {
  const { user, isAdmin, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate(ROUTES.LOGIN, { replace: true });
  };

  return (
    <header className="header">
      <Button
        variant="ghost"
        size="sm"
        className="header__menu"
        onClick={onToggleSidebar}
        aria-label="Mở menu"
        leftIcon={<Icon name="menu" />}
      />

      <div className="header__spacer" />

      <div className="header__actions">
        <ThemeToggle />

        {user && (
          <div className="header__user">
            <span className="avatar" aria-hidden="true">
              {getInitials(user.full_name, user.email[0]?.toUpperCase())}
            </span>
            <div className="header__user-info">
              <span className="header__user-name">{user.full_name || user.email}</span>
              {isAdmin && <Badge variant="primary">Admin</Badge>}
            </div>
          </div>
        )}

        <Button
          variant="ghost"
          size="sm"
          onClick={handleLogout}
          leftIcon={<Icon name="logout" />}
          title="Đăng xuất"
        >
          <span className="header__logout-text">Đăng xuất</span>
        </Button>
      </div>
    </header>
  );
}
