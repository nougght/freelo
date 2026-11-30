import { ApiError, configureApi } from '@freelo/shared/api';
import { QueryClient } from '@tanstack/react-query';

import { useAuthStore } from '@/features/auth/auth-store';

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      // a 4xx response will not change on retry
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status < 500) return false;
        return failureCount < 2;
      },
    },
  },
});

configureApi({
  baseUrl: '/api/v1',
  getAccessToken: () => useAuthStore.getState().getValidToken(),
  onUnauthorized: () => {
    useAuthStore.getState().clearSession();
    queryClient.clear();
  },
});
