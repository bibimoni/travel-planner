'use client';

import { useSyncExternalStore } from 'react';

/** `true` while the media query matches; `false` on the server. */
export function useMediaQuery(query: string) {
  return useSyncExternalStore(
    notify => {
      const mq = window.matchMedia(query);
      mq.addEventListener('change', notify);
      return () => mq.removeEventListener('change', notify);
    },
    () => window.matchMedia(query).matches,
    () => false
  );
}
