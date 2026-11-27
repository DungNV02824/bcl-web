import { RouterProvider } from 'react-router-dom';

import { PageLoader } from '@/components';

import { router } from './router';

export function AppRouter() {
  return (
    <RouterProvider
      router={router}
      fallbackElement={<PageLoader />}
      future={{ v7_startTransition: true }}
    />
  );
}
