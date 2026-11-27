import { useEffect, useSyncExternalStore } from 'react';
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

type ThemePreference = 'light' | 'dark' | 'system';

interface ThemeState {
  preference: ThemePreference;
  setPreference: (p: ThemePreference) => void;
}

// also read by the inline script in index.html to apply the theme before first paint
export const useThemeStore = create<ThemeState>()(
  persist((set) => ({ preference: 'system', setPreference: (preference) => set({ preference }) }), {
    name: 'freelo.theme',
  }),
);

const media = window.matchMedia('(prefers-color-scheme: dark)');

function subscribeSystem(cb: () => void) {
  media.addEventListener('change', cb);
  return () => media.removeEventListener('change', cb);
}

export function useResolvedTheme(): 'light' | 'dark' {
  const preference = useThemeStore((s) => s.preference);
  const systemDark = useSyncExternalStore(subscribeSystem, () => media.matches);
  if (preference === 'system') return systemDark ? 'dark' : 'light';
  return preference;
}

export function useApplyTheme() {
  const theme = useResolvedTheme();
  useEffect(() => {
    document.documentElement.classList.toggle('dark', theme === 'dark');
    document.documentElement.style.colorScheme = theme;
  }, [theme]);
}
