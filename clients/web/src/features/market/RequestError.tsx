import { errorMessage } from '@/lib/api-error';

import styles from './MarketPage.module.css';

export function RequestError({ error }: { error: unknown }) {
  return error ? <p role="alert" className={styles.error}>{errorMessage(error)}</p> : null;
}
