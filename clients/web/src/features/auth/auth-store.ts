import type { AuthResponse } from '@freelo/shared/api';
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface AuthState {
  accessToken: string | null;
  expiresAt: number | null;
  // set on explicit logout: RequireAuth redirects home instead of to login
  signedOut: boolean;
  setSession: (res: AuthResponse) => void;
  clearSession: (reason?: 'signout') => void;
  getValidToken: () => string | null;
}

// no refresh token yet: an expired access token is dropped and the user logs in again
export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      accessToken: null,
      expiresAt: null,
      signedOut: false,
      setSession: (res) =>
        set({ accessToken: res.accessToken, expiresAt: Date.now() + res.expiresIn * 1000, signedOut: false }),
      clearSession: (reason) => set({ accessToken: null, expiresAt: null, signedOut: reason === 'signout' }),
      getValidToken: () => {
        const { accessToken, expiresAt } = get();
        if (!accessToken || !expiresAt) return null;
        if (Date.now() >= expiresAt) {
          set({ accessToken: null, expiresAt: null });
          return null;
        }
        return accessToken;
      },
    }),
    {
      name: 'freelo.auth',
      partialize: ({ accessToken, expiresAt }) => ({ accessToken, expiresAt }),
    },
  ),
);

export const useIsAuthenticated = () =>
  useAuthStore((s) => s.accessToken !== null && s.expiresAt !== null && Date.now() < s.expiresAt);
