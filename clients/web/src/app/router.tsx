import { createBrowserRouter } from 'react-router';

import { AppLayout } from '@/components/AppLayout';
import { PageMessage } from '@/components/page-state';
import { AuthPage } from '@/features/auth/AuthPage';
import { GuestOnly, RequireAuth } from '@/features/auth/guards';
import { DealsPage } from '@/features/market/DealsPage';
import { MarketPage } from '@/features/market/MarketPage';
import { MePage, ProfilePage } from '@/features/profile/ProfilePage';
import { ProfileSettingsPage } from '@/features/profile/ProfileSettingsPage';
import { WalletPage } from '@/features/wallet/WalletPage';

export const router = createBrowserRouter([
  {
    element: <AppLayout />,
    children: [
      { index: true, element: <MarketPage key="orders" catalog="orders" /> },
      { path: 'orders', element: <MarketPage key="orders" catalog="orders" /> },
      { path: 'services', element: <MarketPage key="services" catalog="services" /> },
      {
        element: <GuestOnly />,
        children: [
          { path: 'login', element: <AuthPage mode="login" /> },
          { path: 'signup', element: <AuthPage mode="signup" /> },
        ],
      },
      { path: 'u/:username', element: <ProfilePage /> },
      {
        element: <RequireAuth />,
        children: [
          { path: 'me', element: <MePage /> },
          { path: 'deals', element: <DealsPage /> },
          { path: 'wallet', element: <WalletPage /> },
          { path: 'settings/profile', element: <ProfileSettingsPage /> },
        ],
      },
      { path: '*', element: <PageMessage title="Страница не найдена" text="Проверьте адрес или вернитесь на главную." /> },
    ],
  },
]);
