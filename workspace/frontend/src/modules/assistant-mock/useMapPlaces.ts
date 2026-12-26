import type { MapPlace } from './types';

import ms from 'ms';
import { useQuery, type QueryClient } from '@tanstack/react-query';

import { refreshSession } from '@/shared/lib/api';
import { getAccessToken } from '@/shared/lib/session';

import { assistantApi } from './services/assistant.api';

// The seed tags the lodging's name with "(base)", which is not for readers.
// Kept outside the hook so it runs once per answer, not once per render.
const withoutBaseTag = (places: MapPlace[]) =>
  places.map(p => ({ ...p, name: p.name.replace(/\s*\(base\)$/i, '') }));

const catalogue = {
  // The catalogue only changes when the seed does.
  staleTime: ms('10m'),
  queryKey: ['map-places'],
};

export const useMapPlaces = () =>
  useQuery({
    ...catalogue,
    select: withoutBaseTag,
    queryFn: () => assistantApi.mapPlaces(),
  });

/**
 * For a page still behind the sign-in check: shares its session refresh, and
 * leaves the redirect to it when there is no session.
 */
export const prefetchMapPlaces = (client: QueryClient) =>
  client.prefetchQuery({
    ...catalogue,
    queryFn: async () => {
      if (!getAccessToken()) await refreshSession();
      return assistantApi.mapPlaces();
    },
  });
