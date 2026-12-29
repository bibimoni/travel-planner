import type { Trip } from '@/modules/trips/types';
import type { Plan, SuggestPlanInput } from '@/modules/assistant-mock/types';
import type {
  KeptPlan,
  PlanDetail,
  PlanItinerary,
  SuggestionParams,
  SuggestionResult,
} from '@/modules/plans/types';

import { toast } from 'sonner';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api, ApiError } from '@/shared/lib/api';
import { isGinTripId } from '@/modules/trips/tripId';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { assistantApi } from '@/modules/assistant-mock/services/assistant.api';

import { toPlanDetail } from './plans.gin';

export const plansApi = {
  params: (tripId: string) =>
    api.get<SuggestionParams>(ENDPOINTS.TRIPS.PLAN_PARAMS(tripId)),
  remove: (tripId: string, planId: string) =>
    api.delete(ENDPOINTS.TRIPS.PLAN(tripId, planId)),
  finalize: (tripId: string, planId: string) =>
    api.post<Trip>(ENDPOINTS.TRIPS.PLAN_FINALIZE(tripId, planId)),
  itinerary: (tripId: string, planId: string) =>
    api.get<PlanItinerary>(ENDPOINTS.TRIPS.PLAN_ITINERARY(tripId, planId)),
  keep: (tripId: string, input: { name?: string; suggestionId: string }) =>
    api.post<KeptPlan>(ENDPOINTS.TRIPS.PLANS(tripId), input),
  suggest: (tripId: string, input: { extra?: string; notifyGroup?: boolean }) =>
    api.post<SuggestionResult>(ENDPOINTS.TRIPS.PLAN_SUGGEST(tripId), input),
  detail: async (tripId: string, planId: string) =>
    isGinTripId(tripId)
      ? toPlanDetail(await assistantApi.getPlan(tripId, planId))
      : api.get<PlanDetail>(ENDPOINTS.TRIPS.PLAN_DETAIL(tripId, planId)),
  list: async (tripId: string) =>
    isGinTripId(tripId)
      ? (await assistantApi.keptPlans(tripId)).plans.map(
          plan => toPlanDetail(plan).plan
        )
      : api.get<KeptPlan[]>(ENDPOINTS.TRIPS.PLANS(tripId)),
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

/** The chặng of each day along the streets; only Gin knows them. */
export const usePlanLegs = (tripId: string, planId?: string) => {
  const { data } = useQuery({
    enabled: !!planId && isGinTripId(tripId),
    queryFn: () => assistantApi.planPaths(tripId, planId!),
    queryKey: ['trips', tripId, 'plans', planId, 'paths'] as const,
  });
  return (day?: number) => data?.days.find(d => d.day === day)?.legs;
};

/** Without legs the maps draw straight lines, so that counts too. */
export const hasStraightLine = (legs?: { straight: boolean }[]) =>
  !legs || legs.some(leg => leg.straight);

/** For the maps that dash what is straight. */
export const STRAIGHT_LINE_NOTE =
  'Đoạn nét đứt chỉ minh hoạ thứ tự đi, không phải đường phố.';

export const useSuggestionParams = (tripId: string, enabled: boolean) =>
  useQuery({
    enabled,
    queryFn: () => plansApi.params(tripId),
    queryKey: ['trips', tripId, 'plan-params'] as const,
  });

const inline = { skipErrorToast: true };

/**
 * "Gợi ý phương án" by the solver (UC-07-0001). It belongs to the workspace, not
 * to the dialog, so closing the dialog does not lose the answer.
 */
export const useSuggestFromSolver = (
  tripId: string,
  {
    onError,
    onResult,
  }: {
    onResult: (plans: Plan[]) => void;
    onError: (error: ApiError) => void;
  }
) =>
  useMutation({
    meta: inline,
    onError: reason => onError(ApiError.from(reason)),
    mutationFn: (input: SuggestPlanInput) =>
      assistantApi.suggest(tripId, input),
    onSuccess: answer => {
      const { found = 1, requested = found } = answer;
      if (found < requested)
        toast.info(`Chỉ lập được ${found}/${requested} phương án khác nhau.`);
      onResult(answer.plans ?? [answer]);
    },
  });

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
    // Refused too: somebody else may have chốt one, or a place just closed.
    onSettled: useRefresh(tripId),
    mutationFn: (planId: string) => plansApi.finalize(tripId, planId),
  });
