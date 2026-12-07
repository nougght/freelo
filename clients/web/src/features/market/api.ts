import { useMutation, useQueryClient } from '@tanstack/react-query';

export type Catalog = 'orders' | 'services';

export const isMockMode = import.meta.env.VITE_API_MOCKS === 'true';

export { money } from '@freelo/shared/presentation';

export function useMarketAction() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (request: () => Promise<unknown>) => request(),
    onSuccess: () => client.invalidateQueries({ queryKey: ['market'] }),
  });
}
