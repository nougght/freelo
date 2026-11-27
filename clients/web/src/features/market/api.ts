import { useMutation, useQueryClient } from '@tanstack/react-query';

export type Catalog = 'orders' | 'services';

export const isMockMode = import.meta.env.VITE_API_MOCKS === 'true';

export const money = new Intl.NumberFormat('ru-RU', {
  style: 'currency',
  currency: 'RUB',
  maximumFractionDigits: 0,
});

export function useMarketAction() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (request: () => Promise<unknown>) => request(),
    onSuccess: () => client.invalidateQueries({ queryKey: ['market'] }),
  });
}
