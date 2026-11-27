import { useEffect, useState } from 'react';

/** Trả về giá trị sau khi `value` ngừng thay đổi trong `delay` ms (dùng cho ô tìm kiếm...). */
export function useDebounce<T>(value: T, delay = 300): T {
  const [debounced, setDebounced] = useState(value);

  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(value), delay);
    return () => window.clearTimeout(timer);
  }, [value, delay]);

  return debounced;
}
