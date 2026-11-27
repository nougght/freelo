import { Navigate, Outlet, useLocation } from 'react-router';

import { useAuthStore, useIsAuthenticated } from '@/features/auth/auth-store';

export function RequireAuth() {
  const isAuthenticated = useIsAuthenticated();
  const signedOut = useAuthStore((s) => s.signedOut);
  const location = useLocation();

  if (!isAuthenticated) {
    if (signedOut) return <Navigate to="/" replace />;
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }
  return <Outlet />;
}

export function GuestOnly() {
  const isAuthenticated = useIsAuthenticated();
  return isAuthenticated ? <Navigate to="/me" replace /> : <Outlet />;
}
