import { useCallback } from 'react';

import { useAsync } from '@/hooks';

import { usersApi } from './api';
import type { ListUsersParams } from './types';

/** Lấy danh sách user có phân trang; tự tải lại khi page/page_size thay đổi. */
export function useUsers({ page, page_size }: ListUsersParams) {
  const fetchUsers = useCallback(
    (signal: AbortSignal) => usersApi.list({ page, page_size }, signal),
    [page, page_size],
  );
  return useAsync(fetchUsers);
}

/** Lấy chi tiết một user theo id. */
export function useUser(id: number) {
  const fetchUser = useCallback((signal: AbortSignal) => usersApi.getById(id, signal), [id]);
  return useAsync(fetchUser);
}
