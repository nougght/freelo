import { Link, NavLink, Outlet, useLocation } from 'react-router';

import { NotificationMenu } from '@/components/NotificationMenu';
import { UserMenu } from '@/components/UserMenu';
import { Button } from '@/components/ui/button';
import { useSession } from '@/features/auth/use-session';

import styles from './AppLayout.module.css';

export function AppLayout() {
  const { isAuthenticated } = useSession();
  const { pathname } = useLocation();

  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <Link to="/" className={styles.logo}>
          Freelo
        </Link>
        <nav className={styles.nav} aria-label="Разделы">
          <NavLink to={pathname === '/orders' ? '/orders' : '/'} end>Заказы</NavLink>
          <NavLink to="/services">Услуги</NavLink>
          {isAuthenticated && <NavLink to="/deals">Сделки</NavLink>}
          {isAuthenticated && <NavLink to="/wallet">Кошелёк</NavLink>}
        </nav>
        <div className={styles.right}>
          {isAuthenticated ? (
            <>
              <NotificationMenu />
              <UserMenu />
            </>
          ) : (
            <>
              <Button asChild variant="ghost">
                <Link to="/login">Войти</Link>
              </Button>
              <Button asChild>
                <Link to="/signup">Регистрация</Link>
              </Button>
            </>
          )}
        </div>
      </header>
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  );
}
