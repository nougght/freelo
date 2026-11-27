import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider } from 'react-router';

import { Toaster } from '@/components/ui/sonner';
import { queryClient } from '@/app/api';
import { router } from '@/app/router';
import { useApplyTheme } from '@/lib/theme';

export function App() {
  useApplyTheme();

  return (
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
      <Toaster position="bottom-right" />
    </QueryClientProvider>
  );
}
