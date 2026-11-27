import { type ChangeEvent, useMemo, useState } from 'react';

import {
  Alert,
  Badge,
  Button,
  Card,
  EmptyState,
  Icon,
  Input,
  Pagination,
  Spinner,
} from '@/components';
import { DEFAULT_PAGE_SIZE, PAGE_SIZE_OPTIONS } from '@/constants';
import { useDebounce } from '@/hooks';
import type { User } from '@/types';
import { formatDateTime } from '@/utils';

import { useUsers } from '../hooks';

const ROLE_LABELS: Record<User['role'], string> = {
  admin: 'Quản trị',
  user: 'Người dùng',
};

function matchesKeyword(user: User, keyword: string): boolean {
  const term = keyword.trim().toLowerCase();
  if (!term) return true;
  return user.email.toLowerCase().includes(term) || user.full_name.toLowerCase().includes(term);
}

export function UsersListPage() {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState<number>(DEFAULT_PAGE_SIZE);
  const [keyword, setKeyword] = useState('');
  const debouncedKeyword = useDebounce(keyword, 300);

  const { data, loading, error, reload } = useUsers({ page, page_size: pageSize });

  // API hiện chưa hỗ trợ tìm kiếm: lọc phía client trong trang đang xem.
  const users = useMemo(
    () => (data?.items ?? []).filter((user) => matchesKeyword(user, debouncedKeyword)),
    [data, debouncedKeyword],
  );

  const handlePageSizeChange = (event: ChangeEvent<HTMLSelectElement>) => {
    setPageSize(Number(event.target.value));
    setPage(1);
  };

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Người dùng</h1>
          <p className="page__subtitle">Danh sách tài khoản trong hệ thống.</p>
        </div>
        <Button
          variant="secondary"
          onClick={reload}
          loading={loading && Boolean(data)}
          leftIcon={<Icon name="refresh" />}
        >
          Tải lại
        </Button>
      </header>

      <Card>
        <div className="toolbar">
          <Input
            className="toolbar__search"
            type="search"
            placeholder="Lọc theo tên hoặc email trong trang này..."
            aria-label="Lọc người dùng"
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
          />
          <label className="toolbar__select">
            <span>Hiển thị</span>
            <select className="select" value={pageSize} onChange={handlePageSizeChange}>
              {PAGE_SIZE_OPTIONS.map((size) => (
                <option key={size} value={size}>
                  {size}
                </option>
              ))}
            </select>
          </label>
        </div>

        {error && (
          <Alert
            variant="error"
            title="Không tải được danh sách người dùng"
            action={
              <Button size="sm" variant="secondary" onClick={reload}>
                Thử lại
              </Button>
            }
          >
            {error.message}
          </Alert>
        )}

        {loading && !data ? (
          <div className="table-loading">
            <Spinner />
          </div>
        ) : users.length === 0 && !error ? (
          <EmptyState
            icon={<Icon name="users" size={32} />}
            title="Không có người dùng"
            description={
              debouncedKeyword ? 'Không có kết quả phù hợp với từ khóa.' : 'Chưa có dữ liệu.'
            }
          />
        ) : (
          users.length > 0 && (
            <div className="table-wrapper" aria-busy={loading}>
              <table className="table">
                <thead>
                  <tr>
                    <th scope="col">ID</th>
                    <th scope="col">Họ tên</th>
                    <th scope="col">Email</th>
                    <th scope="col">Vai trò</th>
                    <th scope="col">Ngày tạo</th>
                  </tr>
                </thead>
                <tbody>
                  {users.map((user) => (
                    <tr key={user.id}>
                      <td className="table__muted">#{user.id}</td>
                      <td>{user.full_name || '—'}</td>
                      <td>{user.email}</td>
                      <td>
                        <Badge variant={user.role === 'admin' ? 'primary' : 'neutral'}>
                          {ROLE_LABELS[user.role]}
                        </Badge>
                      </td>
                      <td className="table__muted">{formatDateTime(user.created_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )
        )}

        {data && (
          <Pagination
            page={data.meta.page}
            pageSize={data.meta.page_size}
            total={data.meta.total}
            onPageChange={setPage}
            disabled={loading}
          />
        )}
      </Card>
    </div>
  );
}
