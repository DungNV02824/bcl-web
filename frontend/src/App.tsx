import { ErrorBoundary } from '@/components';
import { ThemeProvider } from '@/contexts';
import { AppRouter } from '@/routes';

export function App() {
  return (
    <ErrorBoundary>
      <ThemeProvider>
        <AppRouter />
      </ThemeProvider>
    </ErrorBoundary>
  );
}
