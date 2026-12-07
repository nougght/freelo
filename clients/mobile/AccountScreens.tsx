import {
  deliverDeal, fundDeal, getWallet, listDeals, listNotifications, markAllNotificationsRead, markNotificationRead,
  refundDeal, releaseDeal, reviewDeal, topUpWallet, useGetUserProfile, type Deal, type Notification, type User,
} from '@freelo/shared/api';
import { money } from '@freelo/shared/presentation';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { randomUUID } from 'expo-crypto';
import { useRef, useState } from 'react';
import { Text, View } from 'react-native';
import { ActionError, useAction, validAmount } from './forms';
import { Action, Block, Field, Loading, Message, styles } from './ui';

export function Deals({ user, showWallet }: { user: User; showWallet: () => void }) {
  const deals = useQuery({ queryKey: ['deals', user.id], queryFn: ({ signal }) => listDeals({ signal }) });
  return <>
    <ActionError error={deals.error} />
    {deals.isPending && <Loading />}
    {deals.data?.length === 0 && <Message>Сделок пока нет.</Message>}
    {deals.data?.map((deal) => <DealCard key={deal.id} deal={deal} user={user} showWallet={showWallet} />)}
  </>;
}

const dealStatus: Record<string, string> = {
  pending: 'Ожидает резерва', funded: 'Оплата в резерве', delivered: 'Работа сдана',
  released: 'Сделка завершена', refunded: 'Оплата возвращена',
};

function DealCard({ deal, user, showWallet }: { deal: Deal; user: User; showWallet: () => void }) {
  const client = useQueryClient();
  const action = useAction(() => client.invalidateQueries());
  const customer = deal.customerId === user.id;
  const [rating, setRating] = useState(0);
  const [comment, setComment] = useState('');
  return <Block>
    <Text style={styles.title}>{deal.title} · {money.format(deal.amount)}</Text>
    <Message>{dealStatus[deal.status] ?? deal.status}</Message>
    {customer && deal.status === 'pending' && <View style={styles.row}>
      <Action label="Резервировать" disabled={action.busy} onPress={() => void action.run(() => fundDeal(deal.id))} />
      <Action label="Открыть счёт" secondary onPress={showWallet} />
    </View>}
    {!customer && deal.status === 'funded' && <View style={styles.row}>
      <Action label="Сдать работу" disabled={action.busy} onPress={() => void action.run(() => deliverDeal(deal.id))} />
      <Action label="Вернуть оплату" secondary disabled={action.busy} onPress={() => void action.run(() => refundDeal(deal.id))} />
    </View>}
    {customer && deal.status === 'delivered' && <Action label="Принять работу" disabled={action.busy}
      onPress={() => void action.run(() => releaseDeal(deal.id))} />}
    {deal.status === 'released' && (deal.reviewed ? <Message>Ваш отзыв опубликован.</Message> : <>
      <Text style={styles.text}>Оценка</Text>
      <View style={styles.row}>{[1, 2, 3, 4, 5].map((number) =>
        <Action key={number} label={String(number)} secondary={rating !== number} onPress={() => setRating(number)} />)}</View>
      <Field label="Отзыв" value={comment} onChangeText={setComment} multiline maxLength={2000} />
      <Action label="Опубликовать отзыв" disabled={!rating || !comment.trim() || action.busy}
        onPress={() => void action.run(() => reviewDeal(deal.id, { rating, comment: comment.trim() }))} />
    </>)}
    <ActionError error={action.error} />
  </Block>;
}

const entryLabels: Record<string, string> = {
  top_up: 'Тестовое пополнение', hold: 'Резерв', release: 'Выплата исполнителю',
  income: 'Оплата за работу', refund: 'Возврат',
};

export function Wallet({ user }: { user: User }) {
  const client = useQueryClient();
  const action = useAction(() => client.invalidateQueries({ queryKey: ['wallet', user.id] }));
  const query = useQuery({ queryKey: ['wallet', user.id], queryFn: ({ signal }) => getWallet({ signal }) });
  const [amount, setAmount] = useState('');
  const request = useRef<string | null>(null);
  return <>
    <ActionError error={query.error} />
    {query.isPending && <Loading />}
    {query.data && <>
      <Block>
        <Text style={styles.title}>Доступно {money.format(query.data.available)}</Text>
        <Message>В резерве {money.format(query.data.reserved)}</Message>
        <Field label="Сумма, ₽" value={amount} onChangeText={(text) => { request.current = null; setAmount(text); }}
          editable={!action.busy} keyboardType="number-pad" />
        <Action label="Пополнить тестовыми средствами" disabled={!validAmount(amount) || action.busy}
          onPress={() => {
            const requestId = request.current ??= randomUUID();
            void action.run(() => topUpWallet({ amount: Number(amount), requestId }), () => {
              request.current = null;
              setAmount('');
            });
          }} />
        <ActionError error={action.error} />
      </Block>
      <Text style={styles.title}>Последние операции</Text>
      {query.data.entries.length === 0 && <Message>Операций пока нет.</Message>}
      {query.data.entries.map((entry) => <Block key={entry.id}>
        <Text style={styles.text}>{entryLabels[entry.kind]} · {money.format(entry.amount)}</Text>
        <Message>{new Date(entry.createdAt).toLocaleString('ru-RU')}</Message>
      </Block>)}
    </>}
  </>;
}

const notices: Record<string, string> = {
  new_offer: 'Новый отклик', offer_accepted: 'Ваш отклик приняли', service_purchased: 'Вашу услугу заказали',
  deal_funded: 'Заказчик зарезервировал оплату', deal_delivered: 'Исполнитель сдал работу',
  deal_released: 'Оплата зачислена', deal_refunded: 'Оплата возвращена',
};

export function Inbox({ user }: { user: User }) {
  const client = useQueryClient();
  const key = ['inbox', user.id];
  const query = useQuery({ queryKey: key, queryFn: ({ signal }) => listNotifications({ signal }), refetchInterval: 10000 });
  const action = useAction(() => client.invalidateQueries({ queryKey: key }));
  return <>
    {Boolean(query.data?.unread) && <Action label="Отметить все прочитанными" secondary disabled={action.busy}
      onPress={() => void action.run(() => markAllNotificationsRead())} />}
    <ActionError error={query.error ?? action.error} />
    {query.isPending && <Loading />}
    {query.data?.items.length === 0 && <Message>Уведомлений пока нет.</Message>}
    {query.data?.items.map((item) => <Notice key={item.id} item={item} busy={action.busy}
      read={() => void action.run(() => markNotificationRead(item.id))} />)}
  </>;
}

function Notice({ item, busy, read }: { item: Notification; busy: boolean; read: () => void }) {
  const { data: actor } = useGetUserProfile(item.actorId, undefined, { query: { enabled: item.kind === 'new_offer' } });
  return <Block>
    <Text style={item.readAt ? styles.text : styles.title}>{notices[item.kind]} · «{item.subject}»</Text>
    {actor && <Message>{actor.displayName}</Message>}
    <Message>{new Date(item.createdAt).toLocaleString('ru-RU')}</Message>
    {!item.readAt && <Action label="Прочитано" secondary disabled={busy} onPress={read} />}
  </Block>;
}
