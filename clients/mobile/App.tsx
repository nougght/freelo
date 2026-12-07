import { configureApi, getCurrentUser, getRating, listNotifications, login, signup, type AuthResponse, type User } from '@freelo/shared/api';
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import * as SecureStore from 'expo-secure-store';
import { useEffect, useState } from 'react';
import { KeyboardAvoidingView, Platform, RefreshControl, ScrollView, Text, View } from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { Catalog } from './Catalog';
import { Deals, Inbox, Wallet } from './AccountScreens';
import { ActionError, useAction } from './forms';
import { Action, Block, Field, Loading, Message, styles } from './ui';

const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
const defaultApi = process.env.EXPO_PUBLIC_API_URL ?? 'https://freelo.nought.ru';
const storageKey = 'freelo.mobile.session';
type Session = { baseUrl: string; token?: string; expiresAt?: number };

function apiUrl(raw: string) {
  const url = new URL(raw.trim());
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) {
    throw new Error('Invalid API URL');
  }
  const normalized = url.toString().replace(/\/+$/, '');
  return normalized.endsWith('/api/v1') ? normalized : normalized + '/api/v1';
}

const tabs = [
  ['orders', 'Заказы'], ['services', 'Услуги'], ['deals', 'Сделки'], ['wallet', 'Счёт'],
  ['inbox', 'Уведомления'], ['profile', 'Профиль'],
] as const;
type Screen = (typeof tabs)[number][0];

export default function App() {
  return <SafeAreaProvider><QueryClientProvider client={client}><Application /></QueryClientProvider></SafeAreaProvider>;
}

function Application() {
  const [session, setSession] = useState<Session>();
  const [user, setUser] = useState<User>();
  const [screen, setScreen] = useState<Screen>('orders');
  const [refreshing, setRefreshing] = useState(false);
  const unread = useQuery({
    queryKey: ['inbox', user?.id],
    queryFn: ({ signal }) => listNotifications({ signal }),
    enabled: Boolean(user),
    refetchInterval: 10000,
    select: (inbox) => inbox.unread,
  });

  function activate(next: Session) {
    configureApi({
      baseUrl: apiUrl(next.baseUrl),
      getAccessToken: () => next.expiresAt && next.expiresAt > Date.now() ? next.token ?? null : null,
      onUnauthorized: () => { void signOut(next.baseUrl); },
    });
  }

  async function signOut(baseUrl: string) {
    const next = { baseUrl };
    activate(next);
    setSession(next);
    setUser(undefined);
    client.clear();
    await SecureStore.setItemAsync(storageKey, JSON.stringify(next)).catch(() => undefined);
  }

  useEffect(() => {
    let active = true;
    async function restore() {
      let fallback = { baseUrl: defaultApi };
      try {
        const saved = await SecureStore.getItemAsync(storageKey);
        const next: Session = saved ? JSON.parse(saved) : fallback;
        activate(next);
        fallback = { baseUrl: next.baseUrl };
        if (next.token && next.expiresAt && next.expiresAt > Date.now()) {
          const restored = await getCurrentUser();
          if (active) setUser(restored);
        }
        if (active) setSession(next);
      } catch {
        if (active) {
          activate(fallback);
          setSession(fallback);
        }
      }
    }
    void restore();
    return () => { active = false; };
  }, []);

  useEffect(() => {
    if (!user || !session?.expiresAt) return;
    const timeout = setTimeout(() => { void signOut(session.baseUrl); }, Math.max(0, session.expiresAt - Date.now()));
    return () => clearTimeout(timeout);
  }, [session, user]);

  async function authorize(baseUrl: string, authenticate: () => Promise<AuthResponse>) {
    activate({ baseUrl });
    const result = await authenticate();
    const next = { baseUrl, token: result.accessToken, expiresAt: Date.now() + result.expiresIn * 1000 };
    await SecureStore.setItemAsync(storageKey, JSON.stringify(next));
    activate(next);
    client.clear();
    setSession(next);
    setUser(result.user);
    setScreen('orders');
  }

  return <SafeAreaView style={styles.root}>
    <KeyboardAvoidingView style={styles.root} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView contentContainerStyle={styles.body} keyboardShouldPersistTaps="handled"
        refreshControl={user ? <RefreshControl refreshing={refreshing} onRefresh={() => {
          setRefreshing(true);
          void client.refetchQueries({ type: 'active' }).finally(() => setRefreshing(false));
        }} /> : undefined}>
        <Text style={styles.heading}>Freelo</Text>
        {!session ? <Loading /> : !user ? <SignIn initialUrl={session.baseUrl} authorize={authorize} /> : <>
          <View style={styles.row}>
            {tabs.map(([id, label]) => <Action key={id} label={id === 'inbox' && unread.data ? `${label} (${unread.data})` : label} secondary={screen !== id} onPress={() => setScreen(id)} />)}
          </View>
          {(screen === 'orders' || screen === 'services') && <Catalog key={screen} kind={screen} user={user} showDeals={() => setScreen('deals')} />}
          {screen === 'deals' && <Deals user={user} showWallet={() => setScreen('wallet')} />}
          {screen === 'wallet' && <Wallet user={user} />}
          {screen === 'inbox' && <Inbox user={user} />}
          {screen === 'profile' && <Profile user={user} signOut={() => void signOut(session.baseUrl)} />}
        </>}
      </ScrollView>
    </KeyboardAvoidingView>
  </SafeAreaView>;
}

function SignIn({ initialUrl, authorize }: { initialUrl: string; authorize: (url: string, request: () => Promise<AuthResponse>) => Promise<void> }) {
  const [register, setRegister] = useState(false);
  const [url, setUrl] = useState(initialUrl);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [username, setUsername] = useState('');
  const [displayName, setDisplayName] = useState('');
  const action = useAction();
  const enabled = url.trim() && email.trim() && password && (!register || (username.trim() && displayName.trim()));
  return <Block>
    <Text style={styles.title}>{register ? 'Регистрация' : 'Вход'}</Text>
    <Field label="Сервер Freelo" value={url} onChangeText={setUrl} autoCapitalize="none" keyboardType="url" />
    <Field label="Электронная почта" value={email} onChangeText={setEmail} keyboardType="email-address" autoCapitalize="none" />
    {register && <>
      <Field label="Имя пользователя" value={username} onChangeText={setUsername} autoCapitalize="none" />
      <Field label="Отображаемое имя" value={displayName} onChangeText={setDisplayName} />
    </>}
    <Field label="Пароль" value={password} onChangeText={setPassword} secureTextEntry />
    <Action label={register ? 'Создать аккаунт' : 'Войти'} disabled={!enabled || action.busy} onPress={() => {
      const credentials = { email: email.trim(), password };
      void action.run(() => authorize(url.trim(), () => register
        ? signup({ ...credentials, username: username.trim(), displayName: displayName.trim() })
        : login(credentials)));
    }} />
    <Action label={register ? 'Уже есть аккаунт' : 'Зарегистрироваться'} secondary disabled={action.busy} onPress={() => setRegister(!register)} />
    <ActionError error={action.error} />
  </Block>;
}

function Profile({ user, signOut }: { user: User; signOut: () => void }) {
  const rating = useQuery({ queryKey: ['rating', user.id], queryFn: ({ signal }) => getRating(user.id, { signal }) });
  return <Block>
    <Text style={styles.title}>{user.profile.displayName}</Text>
    <Message>@{user.profile.username}</Message>
    {rating.data && <Message>{rating.data.count ? `Оценка ${rating.data.average} из 5 · отзывов: ${rating.data.count}` : 'Отзывов пока нет.'}</Message>}
    <ActionError error={rating.error} />
    <Action label="Выйти" secondary onPress={signOut} />
  </Block>;
}
