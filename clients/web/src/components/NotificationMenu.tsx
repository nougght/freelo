import {
  listNotifications,
  markAllNotificationsRead,
  markNotificationRead,
  useGetUserProfile,
  type Notification,
  type NotificationKind,
} from '@freelo/shared/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Bell } from 'lucide-react';
import { Link } from 'react-router';

import { Button } from '@/components/ui/button';
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useSession } from '@/features/auth/use-session';
import { isMockMode } from '@/features/market/api';
import { RequestError } from '@/features/market/RequestError';

import styles from './NotificationMenu.module.css';

const descriptions: Record<Exclude<NotificationKind, 'new_offer'>, string> = {
  offer_accepted: 'Ваш отклик приняли',
  service_purchased: 'Вашу услугу заказали',
  deal_funded: 'Заказчик зарезервировал оплату',
  deal_delivered: 'Исполнитель сдал работу',
  deal_released: 'Заказчик принял работу, оплата зачислена',
  deal_refunded: 'Исполнитель вернул оплату',
};

function Notice({ item, markRead }: { item: Notification; markRead: () => void }) {
  const { data: actor } = useGetUserProfile(item.actorId, undefined, { query: { enabled: item.kind === 'new_offer' } });
  const route = item.kind === 'new_offer' ? '/orders?order=' : '/deals?deal=';
  return (
    <DropdownMenuItem asChild onSelect={markRead}>
      <Link className={styles.item} data-unread={!item.readAt} to={route + item.targetId}>
        <span>
          {item.kind === 'new_offer'
            ? <>Новый отклик на заказ «{item.subject}»{actor && <> от {actor.displayName}</>}</>
            : <>{descriptions[item.kind]} · «{item.subject}»</>}
        </span>
        <time dateTime={item.createdAt}>{new Date(item.createdAt).toLocaleString('ru-RU')}</time>
      </Link>
    </DropdownMenuItem>
  );
}

export function NotificationMenu() {
  const { user } = useSession();
  const client = useQueryClient();
  const queryKey = ['notifications', user?.id];
  const notices = useQuery({
    queryKey,
    queryFn: ({ signal }) => listNotifications({ signal }),
    enabled: Boolean(user) && !isMockMode,
    refetchInterval: 10_000,
    refetchOnWindowFocus: 'always',
  });
  const mark = useMutation({
    mutationFn: (id?: string) => id ? markNotificationRead(id) : markAllNotificationsRead(),
    onSuccess: () => client.invalidateQueries({ queryKey }),
  });
  const unread = notices.data?.unread ?? 0;

  if (isMockMode) return null;

  return (
    <DropdownMenu onOpenChange={(open) => { if (open && user) void notices.refetch(); }}>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className={styles.trigger} aria-label={unread ? `Уведомления, непрочитанных: ${unread}` : 'Уведомления'}>
          <Bell aria-hidden="true" />
          {unread > 0 && <span className={styles.badge} aria-hidden="true">{unread > 99 ? '99+' : unread}</span>}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className={styles.content}>
        <DropdownMenuLabel>Уведомления</DropdownMenuLabel>
        {unread > 0 && (
          <DropdownMenuItem disabled={mark.isPending} onSelect={(event) => { event.preventDefault(); mark.mutate(undefined); }}>
            Прочитать все
          </DropdownMenuItem>
        )}
        <DropdownMenuSeparator />
        <RequestError error={notices.error ?? mark.error} />
        {notices.isPending && <div className={styles.empty} role="status">Загрузка…</div>}
        {notices.data?.items.length === 0 && <div className={styles.empty}>Уведомлений пока нет.</div>}
        {notices.data?.items.map((item) => (
          <Notice key={item.id} item={item} markRead={() => { if (!item.readAt) mark.mutate(item.id); }} />
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
