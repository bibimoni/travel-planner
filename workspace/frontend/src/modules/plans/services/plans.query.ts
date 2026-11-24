import type { KeptPlan, PlanItinerary } from '@/modules/plans/types';

import { useQuery } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const plansApi = {
  list: (tripId: string) => api.get<KeptPlan[]>(ENDPOINTS.TRIPS.PLANS(tripId)),
  itinerary: (tripId: string, planId: string) =>
    api.get<PlanItinerary>(ENDPOINTS.TRIPS.PLAN_ITINERARY(tripId, planId)),
};

export const planKeys = {
  list: (tripId: string) => ['trips', tripId, 'plans'] as const,
  itinerary: (tripId: string, planId: string) =>
    ['trips', tripId, 'plans', planId, 'itinerary'] as const,
};

export const useKeptPlans = (tripId: string) =>
  useQuery({
    queryKey: planKeys.list(tripId),
    queryFn: () => plansApi.list(tripId),
  });

export const useItinerary = (tripId: string, planId?: string) =>
  useQuery({
    enabled: !!planId,
    queryKey: planKeys.itinerary(tripId, planId ?? ''),
    queryFn: () => plansApi.itinerary(tripId, planId!),
  });
