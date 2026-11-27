import { getGetCurrentUserQueryKey, useGetCurrentUser, type AuthResponse } from '@freelo/shared/api';
import { useQueryClient } from '@tanstack/react-query';
import { useCallback } from 'react';

import { useAuthStore, useIsAuthenticated } from '@/features/auth/auth-store';

export function useSession() {
  const isAuthenticated = useIsAuthenticated();
  const query = useGetCurrentUser({ query: { enabled: isAuthenticated } });

  return {
    isAuthenticated,
    user: isAuthenticated ? query.data : undefined,
    isLoading: isAuthenticated && query.isPending,
    error: isAuthenticated ? query.error : null,
  };
}

// seeds the cache from the auth response to avoid refetching /users/me
export function useStartSession() {
  const queryClient = useQueryClient();
  const setSession = useAuthStore((s) => s.setSession);

  return useCallback(
    (res: AuthResponse) => {
      setSession(res);
      queryClient.setQueryData(getGetCurrentUserQueryKey(), res.user);
    },
    [queryClient, setSession],
  );
}

export function useLogout() {
  const queryClient = useQueryClient();
  const clearSession = useAuthStore((s) => s.clearSession);

  return useCallback(() => {
    clearSession('signout');
    queryClient.clear();
  }, [queryClient, clearSession]);
}
