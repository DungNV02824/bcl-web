import { NavLink } from 'react-router-dom';

import { logoUrl } from '@/assets';
import { Icon, type IconName } from '@/components';
import { APP_CONFIG, ROUTES } from '@/constants';
import { useAuth } from '@/hooks';
import type { UserRole } from '@/types';
import { cn } from '@/utils';

interface NavItem {
  to: string;
  label: string;
  icon: IconName;
  /** Nếu có, chỉ hiển thị với các role này. */
  roles?: UserRole[];
}

const NAV_ITEMS: NavItem[] = [
  { to: ROUTES.DASHBOARD, label: 'Tổng quan', icon: 'dashboard' },
  { to: ROUTES.USERS, label: 'Người dùng', icon: 'users', roles: ['admin'] },
];

export interface SidebarProps {
  open: boolean;
  onNavigate: () => void;
}

export function Sidebar({ open, onNavigate }: SidebarProps) {
  const { hasRole } = useAuth();
  const items = NAV_ITEMS.filter((item) => !item.roles || hasRole(...item.roles));

  return (
    <aside className={cn('sidebar', open && 'is-open')} aria-label="Điều hướng chính">
      <div className="sidebar__brand">
        <img src={logoUrl} alt="" width={28} height={28} />
        <span>{APP_CONFIG.name}</span>
      </div>

      <nav className="sidebar__nav">
        {items.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            onClick={onNavigate}
            className={({ isActive }) => cn('sidebar__link', isActive && 'is-active')}
          >
            <Icon name={item.icon} />
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>

      <div className="sidebar__footer">
        v{__APP_VERSION__} · {APP_CONFIG.env}
      </div>
    </aside>
  );
}
