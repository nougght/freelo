import { Loader2Icon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-router';

import { Button } from '@/components/ui/button';

import styles from './page-state.module.css';

export function PageSpinner() {
  return (
    <div className={styles.center} aria-busy="true">
      <Loader2Icon className="size-6 animate-spin text-muted-foreground" />
    </div>
  );
}

interface PageMessageProps {
  title: string;
  text?: ReactNode;
  action?: ReactNode;
}

export function PageMessage({ title, text, action }: PageMessageProps) {
  return (
    <div className={styles.center}>
      <div className={styles.message}>
        <h1 className={styles.title}>{title}</h1>
        {text && <p className={styles.text}>{text}</p>}
        {action ?? (
          <Button asChild variant="secondary">
            <Link to="/">На главную</Link>
          </Button>
        )}
      </div>
    </div>
  );
}
