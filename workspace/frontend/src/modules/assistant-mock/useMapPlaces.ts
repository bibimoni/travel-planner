import { useQuery } from '@tanstack/react-query';

import { assistantApi } from './services/assistant.api';

export const useMapPlaces = () =>
  useQuery({
    queryKey: ['map-places'],
    queryFn: () => assistantApi.mapPlaces(),
  });
