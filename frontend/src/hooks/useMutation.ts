import { useCallback, useEffect, useRef, useState } from 'react';

import { ApiError } from '@/services';

/**
 * Quản lý trạng thái cho một thao tác ghi (submit form, gọi POST...).
 * `mutate` không ném lỗi: trả về kết quả, hoặc `null` nếu thất bại (lỗi nằm trong `error`).
 */
export function useMutation<TVariables, TResult>(
  mutationFn: (variables: TVariables) => Promise<TResult>,
) {
  const fnRef = useRef(mutationFn);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    fnRef.current = mutationFn;
  }, [mutationFn]);

  const mutate = useCallback(async (variables: TVariables): Promise<TResult | null> => {
    setLoading(true);
    setError(null);
    try {
      return await fnRef.current(variables);
    } catch (err) {
      setError(ApiError.fromUnknown(err));
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const reset = useCallback(() => setError(null), []);

  return { mutate, loading, error, reset };
}
