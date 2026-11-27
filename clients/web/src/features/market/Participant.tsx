import { useGetUserProfile } from '@freelo/shared/api';
import { Link } from 'react-router';

import { profilePath } from '@/features/profile/profile';

import styles from './MarketPage.module.css';

export function Participant({ id, label }: { id: string; label: string }) {
  const { data } = useGetUserProfile(id);

  return (
    <p className={styles.muted}>
      {label}{data && <> · <Link className={styles.profileLink} to={profilePath(data)}>{data.displayName}</Link></>}
    </p>
  );
}
