import { Component, type ErrorInfo, type ReactNode } from 'react';

import { Button } from './Button';

interface ErrorBoundaryProps {
  children: ReactNode;
  /** UI thay thế khi có lỗi; mặc định là màn hình lỗi chung. */
  fallback?: (error: Error, reset: () => void) => ReactNode;
}

interface ErrorBoundaryState {
  error: Error | null;
}

/** Bắt lỗi render ở cây component con để tránh trắng toàn bộ ứng dụng. */
export class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  override state: ErrorBoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error };
  }

  override componentDidCatch(error: Error, info: ErrorInfo): void {
    // Điểm tích hợp dịch vụ giám sát lỗi (Sentry...) nếu cần.
    console.error('[ErrorBoundary]', error, info.componentStack);
  }

  private reset = (): void => {
    this.setState({ error: null });
  };

  override render(): ReactNode {
    const { error } = this.state;
    if (!error) return this.props.children;

    if (this.props.fallback) return this.props.fallback(error, this.reset);

    return (
      <div className="error-screen" role="alert">
        <h1 className="error-screen__title">Đã có lỗi xảy ra</h1>
        <p className="error-screen__message">
          Ứng dụng gặp sự cố không mong muốn. Vui lòng thử lại hoặc tải lại trang.
        </p>
        {import.meta.env.DEV && <pre className="error-screen__detail">{error.message}</pre>}
        <div className="error-screen__actions">
          <Button variant="secondary" onClick={this.reset}>
            Thử lại
          </Button>
          <Button onClick={() => window.location.reload()}>Tải lại trang</Button>
        </div>
      </div>
    );
  }
}
