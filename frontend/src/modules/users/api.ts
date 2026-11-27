import { http } from '@/services';
import type { PaginatedResult, User } from '@/types';

import type { ListUsersParams } from './types';

export const usersApi = {
  /** GET /users?page=&page_size= (Bearer, role admin) */
  list(params: ListUsersParams, signal?: AbortSignal): Promise<PaginatedResult<User>> {
    return http.getPaginated<User>('/users', { params, signal });
  },

  /** GET /users/:id (Bearer) */
  getById(id: number, signal?: AbortSignal): Promise<User> {
    return http.get<User>(`/users/${id}`, { signal });
  },
};
