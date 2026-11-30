import {
  getGetCurrentUserQueryKey,
  getGetFreelanceProfileQueryKey,
  useDeleteCurrentFreelanceProfile,
  useGetFreelanceProfile,
  useUpdateCurrentUserProfile,
  useUpsertCurrentFreelanceProfile,
  type FreelanceProfile,
  type User,
} from '@freelo/shared/api';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { Link } from 'react-router';
import { toast } from 'sonner';
import { z } from 'zod';

import { FormField } from '@/components/form-field';
import { PageSpinner } from '@/components/page-state';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { usernameSchema } from '@/features/auth/schemas';
import { useSession } from '@/features/auth/use-session';
import { profilePath, useInvalidatePublicProfile } from '@/features/profile/profile';
import { errorKey, errorMessage, isNotFound } from '@/lib/api-error';

import styles from './ProfileSettingsPage.module.css';

export function ProfileSettingsPage() {
  const { user } = useSession();
  if (!user) return <PageSpinner />;

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <h1 className={styles.title}>Настройки профиля</h1>
        <Button asChild variant="ghost">
          <Link to={profilePath(user.profile)}>Открыть профиль →</Link>
        </Button>
      </div>
      <AccountForm user={user} />
      <FreelanceSection user={user} />
    </div>
  );
}

const accountSchema = z.object({
  displayName: z.string().trim().min(1, 'Введите имя').max(256, 'Не длиннее 256 символов'),
  username: usernameSchema,
});
type AccountValues = z.infer<typeof accountSchema>;

function AccountForm({ user }: { user: User }) {
  const queryClient = useQueryClient();
  const update = useUpdateCurrentUserProfile();
  const invalidatePublicProfile = useInvalidatePublicProfile();
  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isDirty },
  } = useForm<AccountValues>({
    resolver: zodResolver(accountSchema),
    values: { displayName: user.profile.displayName, username: user.profile.username },
  });

  const onSubmit = handleSubmit((data) =>
    update.mutate(
      { data },
      {
        onSuccess: (profile) => {
          queryClient.setQueryData<User>(getGetCurrentUserQueryKey(), (prev) => prev && { ...prev, profile });
          void invalidatePublicProfile(profile.username);
          reset({ displayName: profile.displayName, username: profile.username });
          toast.success('Профиль сохранён');
        },
        onError: (err) => {
          if (errorKey(err) === 'username_taken') setError('username', { message: errorMessage(err) });
          else toast.error(errorMessage(err));
        },
      },
    ),
  );

  return (
    <form className={styles.section} onSubmit={onSubmit} noValidate>
      <div>
        <h2 className={styles.sectionTitle}>Основное</h2>
        <p className={styles.sectionText}>Видно всем, кто открывает ваш профиль.</p>
      </div>
      <FormField id="displayName" label="Имя" error={errors.displayName}>
        <Input id="displayName" className={styles.input} aria-invalid={!!errors.displayName} {...register('displayName')} />
      </FormField>
      <FormField
        id="username"
        label="Имя пользователя"
        error={errors.username}
        description="Латиница, цифры и _, от 3 до 32 символов. Используется в адресе профиля."
      >
        <Input id="username" className={styles.input} aria-invalid={!!errors.username} {...register('username')} />
      </FormField>
      <div className={styles.readonly}>
        <span>Email</span>
        <span className={styles.mono}>{user.email}</span>
      </div>
      <div className={styles.actions}>
        <Button type="submit" disabled={!isDirty || update.isPending}>
          {update.isPending ? 'Сохраняем…' : 'Сохранить'}
        </Button>
      </div>
    </form>
  );
}

function FreelanceSection({ user }: { user: User }) {
  const query = useGetFreelanceProfile(user.id);

  if (query.isPending) return <section className={styles.section}><PageSpinner /></section>;
  if (query.isError && !isNotFound(query.error)) {
    return (
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>Профиль исполнителя</h2>
        <p className={styles.sectionText}>{errorMessage(query.error)}</p>
      </section>
    );
  }
  return <FreelanceForm user={user} profile={query.data} />;
}

const freelanceSchema = z.object({
  bioShort: z.string().trim().max(100, 'Не длиннее 100 символов'),
  bio: z.string().trim().max(5000, 'Не длиннее 5000 символов'),
});
type FreelanceValues = z.infer<typeof freelanceSchema>;

function FreelanceForm({ user, profile }: { user: User; profile?: FreelanceProfile }) {
  const queryClient = useQueryClient();
  const upsert = useUpsertCurrentFreelanceProfile();
  const remove = useDeleteCurrentFreelanceProfile();
  const invalidatePublicProfile = useInvalidatePublicProfile();
  const queryKey = getGetFreelanceProfileQueryKey(user.id);
  const {
    register,
    handleSubmit,
    watch,
    formState: { errors, isDirty },
  } = useForm<FreelanceValues>({
    resolver: zodResolver(freelanceSchema),
    values: { bioShort: profile?.bioShort ?? '', bio: profile?.bio ?? '' },
  });

  const onSubmit = handleSubmit(({ bioShort, bio }) =>
    upsert.mutate(
      { data: { bioShort: bioShort || undefined, bio: bio || undefined } },
      {
        onSuccess: (saved) => {
          queryClient.setQueryData(queryKey, saved);
          void invalidatePublicProfile(user.profile.username);
          toast.success(profile ? 'Профиль исполнителя сохранён' : 'Профиль исполнителя создан');
        },
        onError: (err) => toast.error(errorMessage(err)),
      },
    ),
  );

  const onDelete = () => {
    if (!window.confirm('Удалить профиль исполнителя? Рейтинг и описание пропадут.')) return;
    remove.mutate(undefined, {
      onSuccess: () => {
        queryClient.removeQueries({ queryKey });
        void invalidatePublicProfile(user.profile.username);
        toast.success('Профиль исполнителя удалён');
      },
      onError: (err) => toast.error(errorMessage(err)),
    });
  };

  const bioShortLength = watch('bioShort').length;

  return (
    <form id="freelance" className={styles.section} onSubmit={onSubmit} noValidate>
      <div>
        <h2 className={styles.sectionTitle}>Профиль исполнителя</h2>
        <p className={styles.sectionText}>
          {profile
            ? 'Заказчики видят его в каталоге и в ваших откликах.'
            : 'Пока не заполнен. Без него можно размещать заказы, но не откликаться на них.'}
        </p>
      </div>
      <FormField id="bioShort" label="Специализация" error={errors.bioShort} description={`${bioShortLength} / 100`}>
        <Input
          id="bioShort"
          placeholder="Например: вёрстка на Tilda и Webflow, адаптив"
          className={styles.input}
          aria-invalid={!!errors.bioShort}
          {...register('bioShort')}
        />
      </FormField>
      <FormField id="bio" label="О себе" error={errors.bio} description="Опыт, инструменты, с какими задачами помогаете.">
        <Textarea id="bio" rows={8} className={styles.textarea} aria-invalid={!!errors.bio} {...register('bio')} />
      </FormField>
      <div className={styles.actions}>
        {profile && (
          <Button type="button" variant="ghost" className={styles.danger} onClick={onDelete} disabled={remove.isPending}>
            Удалить профиль исполнителя
          </Button>
        )}
        <Button type="submit" disabled={(!isDirty && !!profile) || upsert.isPending}>
          {upsert.isPending ? 'Сохраняем…' : profile ? 'Сохранить' : 'Создать профиль'}
        </Button>
      </div>
    </form>
  );
}
