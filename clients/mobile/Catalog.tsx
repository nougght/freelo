import {
  acceptOffer, buyService, createOffer, createOrder, createService, listOffers, listOrders, listServices,
  type Listing, type User,
} from '@freelo/shared/api';
import { money } from '@freelo/shared/presentation';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Text, View } from 'react-native';
import { ActionError, PublicationForm, useAction } from './forms';
import { Action, Block, Loading, Message, styles } from './ui';

export function Catalog({ kind, user, showDeals }: { kind: 'orders' | 'services'; user: User; showDeals: () => void }) {
  const [creating, setCreating] = useState(false);
  const client = useQueryClient();
  const action = useAction(() => client.invalidateQueries());
  const orders = kind === 'orders';
  const query = useQuery({
    queryKey: [kind], queryFn: ({ signal }) => (orders ? listOrders : listServices)({ signal }),
  });
  return <>
    <Action label={creating ? 'Закрыть форму' : orders ? 'Новый заказ' : 'Новая услуга'} onPress={() => setCreating(!creating)} secondary />
    {creating && <Block>
      <PublicationForm busy={action.busy} onSubmit={(value) => void action.run(
        () => (orders ? createOrder : createService)(value), () => setCreating(false),
      )} />
      <ActionError error={action.error} />
    </Block>}
    <ActionError error={query.error} />
    {query.isPending && <Loading />}
    {query.data?.length === 0 && <Message>{orders ? 'Заказов пока нет.' : 'Услуг пока нет.'}</Message>}
    {query.data?.map((item) => <ListingCard key={item.id} listing={item} orders={orders} user={user} showDeals={showDeals} />)}
  </>;
}

function ListingCard({ listing, orders, user, showDeals }: {
  listing: Listing; orders: boolean; user: User; showDeals: () => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const client = useQueryClient();
  const action = useAction(() => client.invalidateQueries());
  const owner = listing.ownerId === user.id;
  const offers = useQuery({
    queryKey: ['offers', user.id, listing.id], enabled: orders && expanded,
    queryFn: ({ signal }) => listOffers(listing.id, { signal }),
  });
  return <Block>
    <Text style={styles.title}>{listing.title}</Text>
    <Text style={styles.text}>{listing.description}</Text>
    <Text style={styles.title}>{money.format(listing.amount)}</Text>
    {owner && <Message>{orders ? 'Ваш заказ' : 'Ваша услуга'}</Message>}
    {orders && <Action label={expanded ? 'Скрыть отклики' : 'Отклики'} secondary onPress={() => setExpanded(!expanded)} />}
    {!orders && !owner && listing.status === 'active' && <Action label="Купить услугу" disabled={action.busy}
      onPress={() => void action.run(() => buyService(listing.id), showDeals)} />}
    {expanded && <>
      {offers.isPending && <Loading />}
      <ActionError error={offers.error} />
      {offers.data?.map((offer) => <View key={offer.id} style={styles.group}>
        <Text style={styles.text}>{offer.message} · {money.format(offer.amount)}</Text>
        <Message>{offer.status === 'pending' ? 'Ожидает решения' : offer.status === 'accepted' ? 'Принят' : 'Отклонён'}</Message>
        {owner && offer.status === 'pending' && listing.status === 'open' && <Action label="Принять отклик"
          disabled={action.busy} onPress={() => void action.run(() => acceptOffer(offer.id), showDeals)} />}
      </View>)}
      {!owner && listing.status === 'open' && offers.data?.length === 0 &&
        <PublicationForm offer busy={action.busy} onSubmit={({ description, amount }) => void action.run(
          () => createOffer(listing.id, { message: description, amount }),
        )} />}
      {(owner || listing.status !== 'open') && offers.data?.length === 0 && <Message>Откликов пока нет.</Message>}
    </>}
    <ActionError error={action.error} />
  </Block>;
}
