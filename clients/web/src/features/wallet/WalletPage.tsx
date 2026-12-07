import { getWallet, topUpWallet, type TopUpRequest, type WalletEntryKind } from '@freelo/shared/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useRef, useState, type FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { useSession } from '@/features/auth/use-session';
import { isMockMode, money } from '@/features/market/api';
import styles from '@/features/market/MarketPage.module.css';
import { RequestError } from '@/features/market/RequestError';

const labels: Record<WalletEntryKind, string> = {
  top_up: 'Тестовое пополнение',
  hold: 'Резерв по сделке',
  release: 'Выплата исполнителю',
  income: 'Оплата за работу',
  refund: 'Возврат из резерва',
};

export function WalletPage() {
  const { user, error, isLoading } = useSession();
  const [amount, setAmount] = useState('');
  const requestId = useRef<string | null>(null);
  const client = useQueryClient();
  const queryKey = ['wallet', user?.id];
  const wallet = useQuery({
    queryKey,
    queryFn: ({ signal }) => getWallet({ signal }),
    enabled: Boolean(user) && !isMockMode,
    refetchOnWindowFocus: 'always',
  });
  const topUp = useMutation({
    mutationFn: (request: TopUpRequest) => topUpWallet(request),
    onSuccess: async () => {
      requestId.current = null;
      setAmount('');
      await client.invalidateQueries({ queryKey });
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (topUp.isPending) return;
    requestId.current ??= crypto.randomUUID();
    topUp.mutate({ amount: Number(amount), requestId: requestId.current });
  }

  return (
    <section className={styles.page}>
      <div className={styles.heading}><h1>Эскроу-счёт</h1></div>
      {isMockMode ? (
        <p className={styles.muted}>Для этого раздела требуется подключение к серверу Freelo.</p>
      ) : (
        <>
          <RequestError error={wallet.error ?? error} />
          {(isLoading || wallet.isLoading) && <p role="status">Загрузка…</p>}
          {wallet.data && (
            <>
              <div className={styles.row}>
                <dl className={styles.balances}>
                  <div><dt>Доступно</dt><dd>{money.format(wallet.data.available)}</dd></div>
                  <div><dt>В резерве</dt><dd>{money.format(wallet.data.reserved)}</dd></div>
                </dl>
                <form onSubmit={submit} className={styles.form}>
                  <label>
                    Сумма, ₽
                    <Input
                      type="number" min={1} max={1_000_000_000} step={1} required
                      disabled={topUp.isPending}
                      value={amount}
                      onChange={(event) => {
                        requestId.current = null;
                        topUp.reset();
                        setAmount(event.target.value);
                      }}
                    />
                  </label>
                  <Button type="submit" disabled={topUp.isPending}>Пополнить тестовыми средствами</Button>
                  <RequestError error={topUp.error} />
                  {topUp.isSuccess && <p role="status">Счёт пополнен.</p>}
                </form>
              </div>
              <section aria-labelledby="wallet-history">
                <h2 id="wallet-history">Последние операции</h2>
                {wallet.data.entries.length === 0 && <p className={styles.muted}>Операций пока нет.</p>}
                <ul className={styles.walletHistory}>
                  {wallet.data.entries.map((entry) => (
                    <li key={entry.id}>
                      <div>
                        {labels[entry.kind]}
                        <div className={styles.muted}>
                          <time dateTime={entry.createdAt}>{new Date(entry.createdAt).toLocaleString('ru-RU')}</time>
                        </div>
                      </div>
                      <span className={styles.amount}>{money.format(entry.amount)}</span>
                    </li>
                  ))}
                </ul>
              </section>
            </>
          )}
        </>
      )}
    </section>
  );
}
