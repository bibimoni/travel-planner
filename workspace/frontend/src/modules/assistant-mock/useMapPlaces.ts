import { useQuery } from '@tanstack/react-query';

import { assistantApi } from './services/assistant.api';

export const useMapPlaces = () =>
  useQuery({
    queryKey: ['map-places'],
    queryFn: () => assistantApi.mapPlaces(),
    // The seed tags the lodging's name with "(base)", which is not for readers.
    select: places =>
      places.map(p => ({ ...p, name: p.name.replace(/\s*\(base\)$/i, '') })),
  });
