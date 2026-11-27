import { useTheme } from '@/contexts';

import { Button } from './Button';
import { Icon } from './Icon';

export function ThemeToggle() {
  const { theme, toggleTheme } = useTheme();
  const label = theme === 'dark' ? 'Chuyển sang giao diện sáng' : 'Chuyển sang giao diện tối';

  return (
    <Button
      variant="ghost"
      size="sm"
      onClick={toggleTheme}
      aria-label={label}
      title={label}
      leftIcon={<Icon name={theme === 'dark' ? 'sun' : 'moon'} />}
    />
  );
}
