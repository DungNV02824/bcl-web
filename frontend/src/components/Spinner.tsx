import { cn } from '@/utils';

export interface SpinnerProps {
  size?: 'sm' | 'md' | 'lg';
  label?: string;
  className?: string;
}

export function Spinner({ size = 'md', label = 'Đang tải...', className }: SpinnerProps) {
  return (
    <span className={cn('spinner', `spinner--${size}`, className)} role="status">
      <span className="sr-only">{label}</span>
    </span>
  );
}
