import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App } from '@/app/App';
import '@/globals.css';

async function enableMocks() {
  if (import.meta.env.VITE_API_MOCKS !== 'true') return;
  const [{ setupWorker }, { handlers }] = await Promise.all([
    import('msw/browser'),
    import('@freelo/shared/api/mocks'),
  ]);
  await setupWorker(...handlers).start({ quiet: true });
}

enableMocks().then(() => {
  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
});
