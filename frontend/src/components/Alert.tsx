import { type ReactNode } from 'react';

import { cn } from '@/utils';

export type AlertVariant = 'info' | 'success' | 'warning' | 'error';

export interface AlertProps {
  variant?: AlertVariant;
  title?: string;
  children?: ReactNode;
  action?: ReactNode;
  className?: string;
}

export function Alert({ variant = 'info', title, children, action, className }: AlertProps) {
  return (
    <div
      className={cn('alert', `alert--${variant}`, className)}
      role={variant === 'error' ? 'alert' : 'status'}
    >
      <div className="alert__body">
        {title && <strong className="alert__title">{title}</strong>}
        {children && <div className="alert__content">{children}</div>}
      </div>
      {action && <div className="alert__action">{action}</div>}
    </div>
  );
}
