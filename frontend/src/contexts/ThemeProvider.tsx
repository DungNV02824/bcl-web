import { type ReactNode, useCallback, useEffect, useMemo, useState } from 'react';

import { STORAGE_KEYS } from '@/constants';
import { storage } from '@/utils';

import { type Theme, ThemeContext, type ThemeContextValue } from './ThemeContext';

function getInitialTheme(): Theme {
  const saved = storage.get(STORAGE_KEYS.THEME);
  if (saved === 'light' || saved === 'dark') return saved;
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

/** Cung cấp theme sáng/tối cho toàn ứng dụng; lưu lựa chọn vào localStorage. */
export function ThemeProvider({ children }: { children: ReactNode }) {
  const [theme, setTheme] = useState<Theme>(getInitialTheme);

  useEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = theme;
    root.style.colorScheme = theme;
    storage.set(STORAGE_KEYS.THEME, theme);
  }, [theme]);

  const toggleTheme = useCallback(() => {
    setTheme((current) => (current === 'dark' ? 'light' : 'dark'));
  }, []);

  const value = useMemo<ThemeContextValue>(
    () => ({ theme, setTheme, toggleTheme }),
    [theme, toggleTheme],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}
