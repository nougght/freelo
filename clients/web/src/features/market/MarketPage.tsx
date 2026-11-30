import {
  acceptOffer,
  buyService,
  createOffer,
  createOrder,
  createService,
  listOffers,
  listOrders,
  listServices,
  type Listing,
} from '@freelo/shared/api';
import { useQuery } from '@tanstack/react-query';
import { useState, type FormEvent } from 'react';
import { Link, useLocation, useNavigate } from 'react-router';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { useSession } from '@/features/auth/use-session';

import { isMockMode, money, useMarketAction, type Catalog } from './api';
import styles from './MarketPage.module.css';
import { Participant } from './Participant';
import { RequestError } from './RequestError';

function SignIn({ children }: { children: string }) {
  const { pathname } = useLocation();
  return (
    <Button asChild variant="outline">
      <Link to="/login" state={{ from: pathname }}>{children}</Link>
    </Button>
  );
}

function AmountField({ catalog, amount }: { catalog: Catalog; amount?: number }) {
  return (
    <label>
      {catalog === 'orders' ? 'Бюджет, ₽' : 'Цена, ₽'}
      <Input name="amount" type="number" min={1} max={1_000_000_000} step={1} defaultValue={amount} required />
    </label>
  );
}

const copy = {
  orders: { heading: 'Заказы', create: 'Опубликовать заказ', empty: 'Заказов пока нет.' },
  services: { heading: 'Услуги', create: 'Опубликовать услугу', empty: 'Услуг пока нет.' },
};

export function MarketPage({ catalog }: { catalog: Catalog }) {
  const { user, isAuthenticated, error } = useSession();
  const [showForm, setShowForm] = useState(false);
  const listings = useQuery({
    queryKey: ['market', catalog],
    queryFn: ({ signal }) => (catalog === 'orders' ? listOrders : listServices)({ signal }),
    enabled: !isMockMode,
    refetchOnWindowFocus: 'always',
  });
  const action = useMarketAction();
  const labels = copy[catalog];

  if (isMockMode) {
    return (
      <section className={styles.page}>
        <div className={styles.heading}><h1>{labels.heading}</h1></div>
        <p className={styles.muted}>Для этого раздела требуется подключение к серверу Freelo.</p>
      </section>
    );
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const create = catalog === 'orders' ? createOrder : createService;
    action.mutate(() => create({
      title: String(form.get('title')).trim(),
      description: String(form.get('description')).trim(),
      amount: Number(form.get('amount')),
    }), { onSuccess: () => setShowForm(false) });
  }

  return (
    <section className={styles.page}>
      <div className={styles.heading}>
        <h1>{labels.heading}</h1>
        {isAuthenticated ? (
          <Button
            aria-expanded={showForm}
            variant={showForm ? 'outline' : 'default'}
            onClick={() => {
              action.reset();
              setShowForm(!showForm);
            }}
            disabled={action.isPending}
          >
            {showForm ? 'Отмена' : labels.create}
          </Button>
        ) : <SignIn>Войти для публикации</SignIn>}
      </div>
      {showForm && isAuthenticated && (
        <form onSubmit={submit} className={styles.form}>
          <label>Название<Input name="title" maxLength={120} required /></label>
          <label>Описание<Textarea name="description" maxLength={4000} required /></label>
          <AmountField catalog={catalog} />
          <RequestError error={action.error} />
          <Button type="submit" disabled={action.isPending}>{labels.create}</Button>
        </form>
      )}
      <RequestError error={listings.error ?? error} />
      {listings.isPending && <p role="status">Загрузка…</p>}
      {listings.data?.length === 0 && <p className={styles.muted}>{labels.empty}</p>}
      {listings.data?.map((listing) => (
        <ListingRow key={listing.id} catalog={catalog} listing={listing} userId={user?.id} />
      ))}
    </section>
  );
}

function ListingRow({ catalog, listing, userId }: { catalog: Catalog; listing: Listing; userId?: string }) {
  const navigate = useNavigate();
  const buying = useMarketAction();
  const [showOffers, setShowOffers] = useState(false);
  const isOrder = catalog === 'orders';
  const own = listing.ownerId === userId;
  const open = listing.status === 'open' || listing.status === 'active';

  return (
    <article className={styles.row}>
      <header className={styles.rowHeading}>
        <h2>{listing.title}</h2>
        <span className={styles.amount}>{money.format(listing.amount)}</span>
      </header>
      <p>{listing.description}</p>
      {!open && <p className={styles.muted}>{listing.status === 'assigned' ? 'Исполнитель выбран' : 'Заказ завершён'}</p>}
      {own ? (
        <p className={styles.muted}>{isOrder ? 'Ваш заказ' : 'Ваша услуга'}</p>
      ) : (
        <Participant id={listing.ownerId} label={isOrder ? 'Заказчик' : 'Исполнитель'} />
      )}
      {userId && isOrder && (
        <Button variant="outline" aria-expanded={showOffers} onClick={() => setShowOffers(!showOffers)}>
          {showOffers ? 'Скрыть отклики' : own || !open ? 'Отклики' : 'Откликнуться'}
        </Button>
      )}
      {showOffers && userId && <OrderOffers listing={listing} own={own} open={open} userId={userId} />}
      {userId && !isOrder && !own && open && (
        <Button
          disabled={buying.isPending}
          onClick={() => buying.mutate(
            () => buyService(listing.id),
            { onSuccess: () => navigate('/deals') },
          )}
        >
          Купить услугу
        </Button>
      )}
      <RequestError error={buying.error} />
    </article>
  );
}

function OrderOffers({ listing, own, open, userId }: { listing: Listing; own: boolean; open: boolean; userId: string }) {
  const navigate = useNavigate();
  const action = useMarketAction();
  const offers = useQuery({
    queryKey: ['market', 'offers', listing.id, userId],
    queryFn: ({ signal }) => listOffers(listing.id, { signal }),
    refetchOnWindowFocus: 'always',
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    action.mutate(() => createOffer(listing.id, {
      message: String(form.get('message')).trim(),
      amount: Number(form.get('amount')),
    }));
  }

  return (
    <div>
      {offers.isPending && <p role="status">Загружаем отклики…</p>}
      <RequestError error={offers.error} />
      {(own || !open) && offers.data?.length === 0 && <p className={styles.muted}>Откликов пока нет.</p>}
      {offers.data?.map((offer) => (
        <div className={styles.offer} key={offer.id}>
          <p>{offer.message}</p>
          {own && <Participant id={offer.freelancerId} label="Исполнитель" />}
          <p className={styles.amount}>{money.format(offer.amount)}</p>
          {offer.status === 'accepted' && <p>Отклик принят</p>}
          {offer.status === 'rejected' && <p>Выбран другой отклик</p>}
          {open && own && offer.status === 'pending' && (
            <Button
              disabled={action.isPending}
              onClick={() => action.mutate(
                () => acceptOffer(offer.id),
                { onSuccess: () => navigate('/deals') },
              )}
            >
              Принять отклик
            </Button>
          )}
          {!own && offer.status === 'pending' && <p>Ожидает ответа</p>}
        </div>
      ))}
      {!own && open && offers.data?.length === 0 && (
        <form onSubmit={submit} className={styles.form}>
          <label>Ваше предложение<Textarea name="message" maxLength={2000} required /></label>
          <label>
            Предлагаемая цена, ₽
            <Input name="amount" type="number" min={1} max={1_000_000_000} step={1} defaultValue={listing.amount} required />
          </label>
          <Button type="submit" disabled={action.isPending}>Отправить отклик</Button>
        </form>
      )}
      <RequestError error={action.error} />
    </div>
  );
}
