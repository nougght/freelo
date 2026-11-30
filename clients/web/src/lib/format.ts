const plural = new Intl.PluralRules('ru-RU');

export function pluralize(n: number, [one, few, many]: [string, string, string]): string {
  const form = plural.select(n);
  const word = form === 'one' ? one : form === 'few' ? few : many;
  return `${n.toLocaleString('ru-RU')} ${word}`;
}

export function formatRating(value: number): string {
  return value.toLocaleString('ru-RU', { minimumFractionDigits: 1, maximumFractionDigits: 1 });
}

export function formatYear(iso: string): number {
  return new Date(iso).getFullYear();
}
