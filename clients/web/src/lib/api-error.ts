import { ApiError } from '@freelo/shared/api';

const messages: Record<string, string> = {
  invalid_credentials: 'Неверный email или пароль',
  invalid_token: 'Сессия истекла, войдите снова',
  user_not_found: 'Пользователь не найден',
  freelance_profile_not_found: 'Профиль исполнителя не заполнен',
  email_taken: 'Этот email уже зарегистрирован',
  username_taken: 'Это имя пользователя уже занято',
  insufficient_balance: 'На счёте недостаточно средств',
  invalid_input: 'Проверьте введённые данные',
  resource_not_found: 'Запись не найдена',
  action_forbidden: 'Это действие вам недоступно',
  state_conflict: 'Действие уже выполнено или недоступно при текущем статусе',
};

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.key && messages[error.key]) return messages[error.key];
    if (error.status >= 500) return 'Сервер не отвечает, попробуйте позже';
  }
  if (error instanceof TypeError) return 'Нет связи с сервером';
  return 'Не удалось выполнить запрос';
}

export function errorKey(error: unknown): string | undefined {
  return error instanceof ApiError ? error.key : undefined;
}

export function isNotFound(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}
