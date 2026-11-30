import {
  deliverDeal,
  fundDeal,
  listDeals,
  releaseDeal,
  reviewDeal,
  type Deal,
} from '@freelo/shared/api';
import { useQuery } from '@tanstack/react-query';
import { useState, type FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { useSession } from '@/features/auth/use-session';

import { isMockMode, money, useMarketAction } from './api';
import styles from './MarketPage.module.css';
import { Participant } from './Participant';
import { RequestError } from './RequestError';

const steps = {
  pending: { status: 'Ожидает резерва', label: 'Зарезервировать сумму', action: fundDeal, byCustomer: true },
  funded: { status: 'Сумма в резерве', label: 'Отметить работу сданной', action: deliverDeal, byCustomer: false },
  delivered: { status: 'Работа сдана', label: 'Принять работу', action: releaseDeal, byCustomer: true },
};

export function DealsPage() {
  const { user, error, isLoading } = useSession();
  const deals = useQuery({
    queryKey: ['market', 'deals', user?.id],
    queryFn: ({ signal }) => listDeals({ signal }),
    enabled: Boolean(user) && !isMockMode,
    refetchOnWindowFocus: 'always',
  });

  if (isMockMode) {
    return (
      <section className={styles.page}>
        <div className={styles.heading}><h1>Сделки</h1></div>
        <p className={styles.muted}>Для этого раздела требуется подключение к серверу Freelo.</p>
      </section>
    );
  }

  return (
    <section className={styles.page}>
      <div className={styles.heading}>
        <h1>Сделки</h1>
        {user && <Button variant="outline" onClick={() => void deals.refetch()} disabled={deals.isFetching}>Обновить</Button>}
      </div>
      <p className={styles.intro}>Резерв и выплата отражаются в сделке. Реальные платежи через Freelo пока недоступны.</p>
      <RequestError error={deals.error} />
      <RequestError error={error} />
      {(isLoading || deals.isLoading) && <p role="status">Загрузка…</p>}
      {deals.data?.length === 0 && <p className={styles.muted}>Сделок пока нет.</p>}
      {user && deals.data?.map((deal) => <DealRow key={deal.id} deal={deal} userId={user.id} />)}
    </section>
  );
}

function DealRow({ deal, userId }: { deal: Deal; userId: string }) {
  const action = useMarketAction();
  const [showReview, setShowReview] = useState(false);
  const step = steps[deal.status as keyof typeof steps];
  const isCustomer = deal.customerId === userId;

  function submitReview(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    action.mutate(() => reviewDeal(deal.id, {
      rating: Number(form.get('rating')),
      comment: String(form.get('comment')).trim(),
    }), { onSuccess: () => setShowReview(false) });
  }

  return (
    <article className={styles.row}>
      <header className={styles.rowHeading}>
        <h2>{deal.title}</h2>
        <span className={styles.amount}>{money.format(deal.amount)}</span>
      </header>
      <p className={styles.muted}>
        {deal.source === 'order' ? 'Заказ' : 'Услуга'} · {step?.status ?? (deal.status === 'released' ? 'Сделка завершена' : 'Статус неизвестен')}
      </p>
      <Participant id={isCustomer ? deal.freelancerId : deal.customerId} label={isCustomer ? 'Исполнитель' : 'Заказчик'} />
      {step && isCustomer === step.byCustomer && (
        <Button
          disabled={action.isPending}
          onClick={() => action.mutate(() => step.action(deal.id))}
        >
          {step.label}
        </Button>
      )}
      {deal.status === 'released' && (deal.reviewed ? (
        <p>Ваш отзыв опубликован</p>
      ) : (
        <>
          <Button
            variant="outline"
            aria-expanded={showReview}
            disabled={action.isPending}
            onClick={() => {
              action.reset();
              setShowReview(!showReview);
            }}
          >
            {showReview ? 'Отмена' : 'Оставить отзыв'}
          </Button>
          {showReview && (
            <form className={styles.form} onSubmit={submitReview}>
              <label>
                Оценка
                <select name="rating" defaultValue="" required>
                  <option value="" disabled>Выберите оценку</option>
                  {[5, 4, 3, 2, 1].map((value) => <option key={value} value={value}>{value} из 5</option>)}
                </select>
              </label>
              <label>Отзыв<Textarea name="comment" maxLength={2000} required /></label>
              <Button type="submit" disabled={action.isPending}>Опубликовать отзыв</Button>
            </form>
          )}
        </>
      ))}
      <RequestError error={action.error} />
    </article>
  );
}
