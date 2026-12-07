import { ApiError } from '@freelo/shared/api';
import { useState } from 'react';
import { Action, Field, Message } from './ui';

export function errorText(error: unknown) {
  if (error instanceof ApiError) {
    if (error.key === 'insufficient_balance') return 'Недостаточно средств. Пополните счёт.';
    if (error.status === 401) return 'Проверьте данные для входа или войдите снова.';
    if (error.status === 409) return 'Действие уже выполнено или недоступно при текущем статусе.';
    if (error.status === 400) return 'Проверьте заполненные поля.';
  }
  return 'Не удалось выполнить запрос. Проверьте подключение к API.';
}

export function useAction(refresh?: () => Promise<unknown>) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>(null);
  async function run(action: () => Promise<unknown>, done?: () => void) {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      await action();
      done?.();
      await refresh?.();
    } catch (problem) {
      setError(problem);
    } finally {
      setBusy(false);
    }
  }
  return { busy, error, run };
}

export function ActionError({ error }: { error: unknown }) {
  return error ? <Message error>{errorText(error)}</Message> : null;
}

export function PublicationForm({ offer, onSubmit, busy }: {
  offer?: boolean;
  onSubmit: (data: { title: string; description: string; amount: number }) => void;
  busy: boolean;
}) {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [amount, setAmount] = useState('');
  const value = Number(amount);
  const valid = (offer || title.trim()) && description.trim() && validAmount(amount);
  return <>
    {!offer && <Field label="Название" value={title} onChangeText={setTitle} maxLength={120} />}
    <Field label={offer ? 'Сопроводительное сообщение' : 'Описание'} value={description}
      onChangeText={setDescription} multiline maxLength={offer ? 2000 : 4000} />
    <Field label="Сумма, ₽" value={amount} onChangeText={setAmount} keyboardType="number-pad" />
    <Action label={offer ? 'Отправить отклик' : 'Опубликовать'} disabled={!valid || busy}
      onPress={() => onSubmit({ title: title.trim(), description: description.trim(), amount: value })} />
  </>;
}

export function validAmount(raw: string) {
  const amount = Number(raw);
  return /^\d+$/.test(raw) && Number.isSafeInteger(amount) && amount >= 1 && amount <= 1_000_000_000;
}
