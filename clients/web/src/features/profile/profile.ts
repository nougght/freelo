import { getGetUserProfileByUsernameQueryKey, useGetUserProfileByUsername, type UserProfile } from '@freelo/shared/api';
import { useQueryClient } from '@tanstack/react-query';

export const usePublicProfile = (username: string) =>
  useGetUserProfileByUsername(username, { withFreelanceProfile: true });

export function useInvalidatePublicProfile() {
  const queryClient = useQueryClient();
  return (username: string) =>
    queryClient.invalidateQueries({ queryKey: getGetUserProfileByUsernameQueryKey(username) });
}

export function profilePath(profile: Pick<UserProfile, 'username'>): string {
  return `/u/${profile.username}`;
}

export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  return parts
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join('');
}
