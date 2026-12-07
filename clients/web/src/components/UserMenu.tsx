import { LogOutIcon, MoonIcon, SettingsIcon, SunIcon, UserIcon, WalletCardsIcon } from 'lucide-react';
import { useNavigate } from 'react-router';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useLogout, useSession } from '@/features/auth/use-session';
import { initials, profilePath } from '@/features/profile/profile';
import { useResolvedTheme, useThemeStore } from '@/lib/theme';

import styles from './UserMenu.module.css';

export function UserMenu() {
  const { user } = useSession();
  const logout = useLogout();
  const navigate = useNavigate();
  const setTheme = useThemeStore((s) => s.setPreference);
  const isDark = useResolvedTheme() === 'dark';

  const name = user?.profile.displayName ?? '';

  return (
    <DropdownMenu>
      <DropdownMenuTrigger className={styles.trigger} aria-label="Меню профиля">
        <Avatar className={styles.avatar}>
          <AvatarFallback className={styles.fallback}>{user ? initials(name) : ''}</AvatarFallback>
        </Avatar>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        {user && (
          <DropdownMenuLabel className={styles.label}>
            <span className={styles.name}>{name}</span>
            <span className={styles.email}>{user.email}</span>
          </DropdownMenuLabel>
        )}
        <DropdownMenuSeparator />
        <DropdownMenuItem disabled={!user} onSelect={() => user && navigate(profilePath(user.profile))}>
          <UserIcon /> Мой профиль
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => navigate('/wallet')}>
          <WalletCardsIcon /> Кошелёк
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => navigate('/settings/profile')}>
          <SettingsIcon /> Настройки профиля
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => setTheme(isDark ? 'light' : 'dark')}>
          {isDark ? <SunIcon /> : <MoonIcon />} {isDark ? 'Светлая тема' : 'Тёмная тема'}
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={logout}>
          <LogOutIcon /> Выйти
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
