import { type ReactNode } from 'react';

import { cn } from '@/utils';

export type BadgeVariant = 'neutral' | 'primary' | 'success' | 'warning' | 'danger';

export function Badge({
  variant = 'neutral',
  children,
}: {
  variant?: BadgeVariant;
  children: ReactNode;
}) {
  return <span className={cn('badge', `badge--${variant}`)}>{children}</span>;
}
