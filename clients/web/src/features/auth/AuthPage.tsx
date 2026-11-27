import { useLogin, useSignup } from '@freelo/shared/api';
import { zodResolver } from '@hookform/resolvers/zod';
import { useForm } from 'react-hook-form';
import { Link, useLocation, useNavigate } from 'react-router';

import { FormField } from '@/components/form-field';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { loginSchema, signupSchema, type LoginValues, type SignupValues } from '@/features/auth/schemas';
import { useStartSession } from '@/features/auth/use-session';
import { errorKey, errorMessage } from '@/lib/api-error';
import { cn } from '@/lib/utils';

import styles from './AuthPage.module.css';

type Mode = 'login' | 'signup';

export function AuthPage({ mode }: { mode: Mode }) {
  const { state } = useLocation();

  return (
    <div className={styles.page}>
      <div className={styles.card}>
        <nav className={styles.tabs}>
          <Link to="/login" state={state} className={cn(styles.tab, mode === 'login' && styles.tabActive)}>
            Вход
          </Link>
          <Link to="/signup" state={state} className={cn(styles.tab, mode === 'signup' && styles.tabActive)}>
            Регистрация
          </Link>
        </nav>
        <h1 className={styles.title}>{mode === 'login' ? 'Вход' : 'Регистрация'}</h1>
        {mode === 'login' ? <LoginForm /> : <SignupForm />}
        <p className={styles.note}>
          Один аккаунт и для заказов, и для работы. Профиль исполнителя можно заполнить позже.
        </p>
      </div>
    </div>
  );
}

function useRedirectAfterAuth() {
  const navigate = useNavigate();
  const location = useLocation();
  const from = (location.state as { from?: string } | null)?.from;
  return () => navigate(from ?? '/', { replace: true });
}

function LoginForm() {
  const startSession = useStartSession();
  const redirect = useRedirectAfterAuth();
  const login = useLogin();
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginValues>({ resolver: zodResolver(loginSchema) });

  const onSubmit = handleSubmit((data) =>
    login.mutate(
      { data },
      {
        onSuccess: (res) => {
          startSession(res);
          redirect();
        },
      },
    ),
  );

  return (
    <form className={styles.form} onSubmit={onSubmit} noValidate>
      {login.isError && (
        <Alert variant="destructive">
          <AlertDescription>{errorMessage(login.error)}</AlertDescription>
        </Alert>
      )}
      <FormField id="email" label="Email" error={errors.email}>
        <Input
          id="email"
          type="email"
          autoComplete="email"
          className={styles.input}
          aria-invalid={!!errors.email}
          {...register('email')}
        />
      </FormField>
      <FormField id="password" label="Пароль" error={errors.password}>
        <Input
          id="password"
          type="password"
          autoComplete="current-password"
          className={styles.input}
          aria-invalid={!!errors.password}
          {...register('password')}
        />
      </FormField>
      <Button type="submit" className={styles.submit} disabled={login.isPending}>
        {login.isPending ? 'Входим…' : 'Войти'}
      </Button>
    </form>
  );
}

function SignupForm() {
  const startSession = useStartSession();
  const redirect = useRedirectAfterAuth();
  const signup = useSignup();
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<SignupValues>({
    resolver: zodResolver(signupSchema),
    defaultValues: { displayName: '', username: '', email: '', password: '' },
  });

  const onSubmit = handleSubmit((data) =>
    signup.mutate(
      { data },
      {
        onSuccess: (res) => {
          startSession(res);
          redirect();
        },
        onError: (err) => {
          const key = errorKey(err);
          if (key === 'email_taken') setError('email', { message: errorMessage(err) });
          if (key === 'username_taken') setError('username', { message: errorMessage(err) });
        },
      },
    ),
  );

  const fieldError = ['email_taken', 'username_taken'].includes(errorKey(signup.error) ?? '');

  return (
    <form className={styles.form} onSubmit={onSubmit} noValidate>
      {signup.isError && !fieldError && (
        <Alert variant="destructive">
          <AlertDescription>{errorMessage(signup.error)}</AlertDescription>
        </Alert>
      )}
      <FormField id="displayName" label="Имя" error={errors.displayName}>
        <Input
          id="displayName"
          autoComplete="name"
          className={styles.input}
          aria-invalid={!!errors.displayName}
          {...register('displayName')}
        />
      </FormField>
      <FormField
        id="username"
        label="Имя пользователя"
        error={errors.username}
        description="Латиница, цифры и _. Будет в адресе профиля: /u/имя"
      >
        <Input
          id="username"
          autoComplete="username"
          className={styles.input}
          aria-invalid={!!errors.username}
          {...register('username')}
        />
      </FormField>
      <FormField id="email" label="Email" error={errors.email}>
        <Input
          id="email"
          type="email"
          autoComplete="email"
          className={styles.input}
          aria-invalid={!!errors.email}
          {...register('email')}
        />
      </FormField>
      <FormField id="password" label="Пароль" error={errors.password} description="Не короче 8 символов">
        <Input
          id="password"
          type="password"
          autoComplete="new-password"
          className={styles.input}
          aria-invalid={!!errors.password}
          {...register('password')}
        />
      </FormField>
      <Button type="submit" className={styles.submit} disabled={signup.isPending}>
        {signup.isPending ? 'Создаём аккаунт…' : 'Зарегистрироваться'}
      </Button>
    </form>
  );
}
