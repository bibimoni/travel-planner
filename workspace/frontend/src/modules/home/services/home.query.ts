import type { HomeFeed } from '@/modules/home/types';
import type { ReferenceTripCard } from '@/modules/community/types';

import { useQuery } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const useHomeFeed = () =>
  useQuery({
    queryKey: ['home'],
    queryFn: () => api.get<HomeFeed>(ENDPOINTS.HOME),
  });

export const useReferenceTrips = () =>
  useQuery({
    queryKey: ['community', 'reference-trips'],
    queryFn: () =>
      api.get<ReferenceTripCard[]>(ENDPOINTS.COMMUNITY.REFERENCE_TRIPS, {
        params: { limit: 3 },
      }),
  });
