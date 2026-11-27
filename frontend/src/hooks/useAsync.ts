import { useCallback, useEffect, useState } from 'react';

import { ApiError } from '@/services';

interface AsyncState<T> {
  data: T | null;
  error: ApiError | null;
  loading: boolean;
}

/**
 * Chạy một hàm bất đồng bộ (thường là gọi API) khi component mount
 * và mỗi khi `asyncFn` thay đổi. Hãy bọc `asyncFn` bằng useCallback.
 *
 * - Tự hủy request cũ qua AbortSignal khi tham số đổi hoặc unmount.
 * - Giữ lại `data` cũ trong lúc tải lại (tránh nháy giao diện khi phân trang).
 */
export function useAsync<T>(asyncFn: (signal: AbortSignal) => Promise<T>) {
  const [state, setState] = useState<AsyncState<T>>({ data: null, error: null, loading: true });
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    setState((prev) => ({ ...prev, loading: true, error: null }));

    asyncFn(controller.signal)
      .then((data) => {
        if (!controller.signal.aborted) {
          setState({ data, error: null, loading: false });
        }
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return;
        setState((prev) => ({ ...prev, error: ApiError.fromUnknown(error), loading: false }));
      });

    return () => controller.abort();
  }, [asyncFn, reloadKey]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);

  return { ...state, reload };
}
