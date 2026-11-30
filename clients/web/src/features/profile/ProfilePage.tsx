import { getRating, type PublicUserProfile } from '@freelo/shared/api';
import { useQuery } from '@tanstack/react-query';
import { Link, Navigate, useParams } from 'react-router';

import { PageMessage, PageSpinner } from '@/components/page-state';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import { useSession } from '@/features/auth/use-session';
import { isMockMode } from '@/features/market/api';
import { Participant } from '@/features/market/Participant';
import { RequestError } from '@/features/market/RequestError';
import { initials, profilePath, usePublicProfile } from '@/features/profile/profile';
import { isNotFound } from '@/lib/api-error';
import { formatRating, formatYear, pluralize } from '@/lib/format';

import styles from './ProfilePage.module.css';

export function MePage() {
  const { user } = useSession();
  return user ? <Navigate to={profilePath(user.profile)} replace /> : <PageSpinner />;
}

export function ProfilePage() {
  const { username = '' } = useParams();
  const { data: profile, error, isPending } = usePublicProfile(username);

  if (isPending) return <PageSpinner />;
  if (!profile) {
    return isNotFound(error) ? (
      <PageMessage title="Профиль не найден" text="Возможно, адрес изменился или пользователь удалил аккаунт." />
    ) : (
      <PageMessage title="Не удалось загрузить профиль" text="Проверьте соединение и обновите страницу." />
    );
  }
  return <Profile profile={profile} />;
}

function Profile({ profile }: { profile: PublicUserProfile }) {
  const { user } = useSession();
  const isOwn = user?.id === profile.id;
  const fp = profile.freelanceProfile;

  return (
    <div className={styles.page}>
      <aside className={styles.card}>
        <Avatar className={styles.avatar}>
          <AvatarFallback className={styles.avatarFallback}>{initials(profile.displayName)}</AvatarFallback>
        </Avatar>
        <div>
          <h1 className={styles.name}>{profile.displayName}</h1>
          <div className={styles.username}>@{profile.username}</div>
          {fp?.bioShort && <p className={styles.headline}>{fp.bioShort}</p>}
          {fp && <div className={styles.since}>Исполнитель на Freelo с {formatYear(fp.createdAt)}</div>}
          {fp && fp.ordersCompleted > 0 && (
            <p className={styles.since}>
              Выполнено {pluralize(fp.ordersCompleted, ['заказ', 'заказа', 'заказов'])}
            </p>
          )}
        </div>

        {isOwn && (
          <Button asChild className={styles.cta}>
            <Link to="/settings/profile">Редактировать профиль</Link>
          </Button>
        )}
      </aside>

      <div className={styles.main}>
        {fp && (
          <section className={styles.section}>
            <h2 className={styles.sectionTitle}>О себе</h2>
            {fp.bio ? (
              <p className={styles.bio}>{fp.bio}</p>
            ) : (
              <p className={styles.empty}>Исполнитель пока ничего о себе не рассказал.</p>
            )}
          </section>
        )}
        {!fp && isOwn && (
          <section className={styles.section}>
            <h2 className={styles.sectionTitle}>Профиль исполнителя</h2>
            <Button asChild variant="outline" className={styles.cta}>
              <Link to="/settings/profile#freelance">Заполнить профиль</Link>
            </Button>
          </section>
        )}
        <Reviews userId={profile.id} />
      </div>
    </div>
  );
}

function Reviews({ userId }: { userId: string }) {
  const rating = useQuery({
    queryKey: ['market', 'rating', userId],
    queryFn: ({ signal }) => getRating(userId, { signal }),
    enabled: !isMockMode,
  });

  return (
    <section className={styles.section}>
      <h2 className={styles.sectionTitle}>Отзывы</h2>
      {isMockMode && <p className={styles.empty}>Подключитесь к серверу Freelo, чтобы увидеть отзывы.</p>}
      <RequestError error={rating.error} />
      {rating.isLoading && <p role="status">Загрузка…</p>}
      {rating.data && (rating.data.count > 0 ? (
        <p>
          {formatRating(rating.data.average)} из 5 · {pluralize(rating.data.count, ['отзыв', 'отзыва', 'отзывов'])}
        </p>
      ) : <p className={styles.empty}>Отзывов пока нет.</p>)}
      {rating.data?.reviews.map((review) => (
        <article className={styles.review} key={review.id}>
          <Participant id={review.reviewerId} label={`${review.rating} из 5`} />
          <p className={styles.bio}>{review.comment}</p>
        </article>
      ))}
    </section>
  );
}
