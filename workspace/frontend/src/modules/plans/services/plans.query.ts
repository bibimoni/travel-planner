import type { Trip } from '@/modules/trips/types';
import type {
  KeptPlan,
  PlanDetail,
  PlanItinerary,
  SuggestionParams,
  SuggestionResult,
} from '@/modules/plans/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const plansApi = {
  list: (tripId: string) => api.get<KeptPlan[]>(ENDPOINTS.TRIPS.PLANS(tripId)),
  params: (tripId: string) =>
    api.get<SuggestionParams>(ENDPOINTS.TRIPS.PLAN_PARAMS(tripId)),
  remove: (tripId: string, planId: string) =>
    api.delete(ENDPOINTS.TRIPS.PLAN(tripId, planId)),
  finalize: (tripId: string, planId: string) =>
    api.post<Trip>(ENDPOINTS.TRIPS.PLAN_FINALIZE(tripId, planId)),
  detail: (tripId: string, planId: string) =>
    api.get<PlanDetail>(ENDPOINTS.TRIPS.PLAN_DETAIL(tripId, planId)),
  itinerary: (tripId: string, planId: string) =>
    api.get<PlanItinerary>(ENDPOINTS.TRIPS.PLAN_ITINERARY(tripId, planId)),
  keep: (tripId: string, input: { name?: string; suggestionId: string }) =>
    api.post<KeptPlan>(ENDPOINTS.TRIPS.PLANS(tripId), input),
  suggest: (tripId: string, input: { extra?: string; notifyGroup?: boolean }) =>
    api.post<SuggestionResult>(ENDPOINTS.TRIPS.PLAN_SUGGEST(tripId), input),
};

export const planKeys = {
  list: (tripId: string) => ['trips', tripId, 'plans'] as const,
  itinerary: (tripId: string, planId: string) =>
    ['trips', tripId, 'plans', planId, 'itinerary'] as const,
};

export const useKeptPlans = (tripId: string, enabled = true) =>
  useQuery({
    enabled,
    queryKey: planKeys.list(tripId),
    queryFn: () => plansApi.list(tripId),
  });

export const useItinerary = (tripId: string, planId?: string) =>
  useQuery({
    enabled: !!planId,
    queryKey: planKeys.itinerary(tripId, planId ?? ''),
    queryFn: () => plansApi.itinerary(tripId, planId!),
  });

export const usePlanDetail = (
  tripId: string,
  planId: null | string | undefined
) =>
  useQuery({
    retry: false,
    enabled: !!planId,
    queryFn: () => plansApi.detail(tripId, planId!),
    queryKey: ['trips', tripId, 'plans', planId, 'detail'] as const,
  });

export const useSuggestionParams = (tripId: string, enabled: boolean) =>
  useQuery({
    enabled,
    queryFn: () => plansApi.params(tripId),
    queryKey: ['trips', tripId, 'plan-params'] as const,
  });

const inline = { skipErrorToast: true };

/** Plans are shown to the requester only; the result is not cached across requests. */
export const useSuggestPlans = (tripId: string) =>
  useMutation({
    meta: inline,
    mutationFn: (input: { extra?: string; notifyGroup?: boolean }) =>
      plansApi.suggest(tripId, input),
  });

const useRefresh = (tripId: string) => {
  const qc = useQueryClient();
  return () => {
    qc.invalidateQueries({ queryKey: ['trips', tripId] });
    qc.invalidateQueries({ queryKey: ['trips', 'list'] });
  };
};

export const useKeepPlan = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (input: { name?: string; suggestionId: string }) =>
      plansApi.keep(tripId, input),
  });

export const useDeletePlan = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (planId: string) => plansApi.remove(tripId, planId),
  });

export const useFinalizePlan = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (planId: string) => plansApi.finalize(tripId, planId),
  });
