import { Link } from 'react-router-dom';

import { Alert, Badge, Button, Card, Icon, Spinner } from '@/components';
import { ROUTES } from '@/constants';
import { useAsync, useAuth } from '@/hooks';
import { healthService } from '@/services';
import { formatDateTime } from '@/utils';

function SystemStatus() {
  const { data, loading, error, reload } = useAsync(healthService.check);

  return (
    <Card
      title="Trạng thái hệ thống"
      description="Kết quả từ GET /api/v1/health"
      actions={
        <Button
          variant="ghost"
          size="sm"
          onClick={reload}
          loading={loading}
          aria-label="Kiểm tra lại"
          leftIcon={<Icon name="refresh" />}
        />
      }
    >
      {loading && !data && <Spinner />}
      {error && (
        <Alert variant="error" title="Không kết nối được API">
          {error.message}
        </Alert>
      )}
      {data && !error && (
        <dl className="description-list">
          <div>
            <dt>API</dt>
            <dd>
              <Badge variant={data.status === 'ok' ? 'success' : 'danger'}>{data.status}</Badge>
            </dd>
          </div>
          <div>
            <dt>Cơ sở dữ liệu</dt>
            <dd>
              <Badge variant={data.db === 'ok' ? 'success' : 'danger'}>{data.db}</Badge>
            </dd>
          </div>
          <div>
            <dt>Phiên bản backend</dt>
            <dd>{data.version}</dd>
          </div>
          <div>
            <dt>Phiên bản frontend</dt>
            <dd>{__APP_VERSION__}</dd>
          </div>
        </dl>
      )}
    </Card>
  );
}

export function DashboardPage() {
  const { user, isAdmin } = useAuth();

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Xin chào, {user?.full_name || user?.email}</h1>
          <p className="page__subtitle">Đây là trang tổng quan của bạn.</p>
        </div>
      </header>

      <div className="grid grid--2">
        <Card title="Tài khoản của bạn">
          {user && (
            <dl className="description-list">
              <div>
                <dt>Họ tên</dt>
                <dd>{user.full_name || '—'}</dd>
              </div>
              <div>
                <dt>Email</dt>
                <dd>{user.email}</dd>
              </div>
              <div>
                <dt>Vai trò</dt>
                <dd>
                  <Badge variant={isAdmin ? 'primary' : 'neutral'}>
                    {isAdmin ? 'Quản trị' : 'Người dùng'}
                  </Badge>
                </dd>
              </div>
              <div>
                <dt>Ngày tạo</dt>
                <dd>{formatDateTime(user.created_at)}</dd>
              </div>
            </dl>
          )}
          {isAdmin && (
            <div className="card__footer-actions">
              <Link className="link" to={ROUTES.USERS}>
                Quản lý người dùng →
              </Link>
            </div>
          )}
        </Card>

        <SystemStatus />
      </div>
    </div>
  );
}
