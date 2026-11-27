import { Spinner } from './Spinner';

/** Loader toàn vùng nội dung, dùng làm fallback cho Suspense (lazy pages). */
export function PageLoader({ message = 'Đang tải...' }: { message?: string }) {
  return (
    <div className="page-loader">
      <Spinner size="lg" label={message} />
      <span className="page-loader__text">{message}</span>
    </div>
  );
}
