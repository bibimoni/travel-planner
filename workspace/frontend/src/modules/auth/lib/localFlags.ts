/**
 * Per-user flags the Gin API does not store yet (first-run onboarding, product
 * tour). Kept in localStorage per browser until the backend has fields for them.
 */
type Flags = { onboarded: boolean; tourCompleted: boolean };

const key = (userId: string) => `ht_user_flags:${userId}`;

export const readFlags = (userId: string): Flags => {
  const fallback: Flags = { onboarded: false, tourCompleted: false };
  if (typeof localStorage === 'undefined') return fallback;
  try {
    return {
      ...fallback,
      ...JSON.parse(localStorage.getItem(key(userId)) ?? '{}'),
    };
  } catch {
    return fallback;
  }
};

export const writeFlags = (userId: string, patch: Partial<Flags>) => {
  const next = { ...readFlags(userId), ...patch };
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem(key(userId), JSON.stringify(next));
  }
  return next;
};
