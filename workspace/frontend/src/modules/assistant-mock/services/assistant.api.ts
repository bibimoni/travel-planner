import type { PlanPaths } from '@/modules/plans/types';
import type {
  Plan,
  MapPlace,
  SystemRequest,
  SuggestionRun,
  PlanParameters,
  SuggestedPlans,
  SuggestPlanInput,
  SystemRequestList,
} from '../types';

import { api } from '@/shared/lib/api';

const requestsPath = (tripId: string) => `/trips/${tripId}/system-requests`;
const plansPath = (tripId: string) => `/trips/${tripId}/plans`;
/** Must exceed plans.suggest_timeout (60 s, workspace/config/api/config.yaml). */
const SUGGEST_TIMEOUT_MS = 75_000;

// A dev page: a stale token shows an error here instead of leaving for /login.
const auth = (accessToken?: string) =>
  accessToken
    ? {
        skipAuthRedirect: true,
        headers: { Authorization: `Bearer ${accessToken}` },
      }
    : undefined;

export const assistantApi = {
  mapPlaces: () => api.get<MapPlace[]>('/map/places'),
  removePlan: (tripId: string, planId: string) =>
    api.delete(`${plansPath(tripId)}/${planId}`),
  history: (tripId: string) =>
    api.get<{ runs: SuggestionRun[] }>(`${plansPath(tripId)}/history`),
  planPaths: (tripId: string, planId: string) =>
    api.get<PlanPaths>(`${plansPath(tripId)}/${planId}/paths`),
  createTrip: (name: string, accessToken: string) =>
    api.post<{ id: string }>('/trips', { name }, auth(accessToken)),
  getPlan: (tripId: string, planId: string, accessToken?: string) =>
    api.get<Plan>(`${plansPath(tripId)}/${planId}`, auth(accessToken)),
  planParameters: (tripId: string, accessToken?: string) =>
    api.get<PlanParameters>(
      `/trips/${tripId}/plan-parameters`,
      auth(accessToken)
    ),
  keptPlans: (tripId: string, accessToken?: string) =>
    api.get<{ plans: Plan[] }>(plansPath(tripId), {
      ...auth(accessToken),
      params: { kept: true },
    }),
  requests: (tripId: string, accessToken?: string, page = 1) =>
    api.get<SystemRequestList>(requestsPath(tripId), {
      ...auth(accessToken),
      params: { page, pageSize: 50 },
    }),
  cancel: (tripId: string, requestId: string, accessToken?: string) =>
    api.post<SystemRequest>(
      `${requestsPath(tripId)}/${requestId}/cancel`,
      undefined,
      auth(accessToken)
    ),
  keep: (tripId: string, planId: string, name: string, accessToken?: string) =>
    api.post<Plan>(
      `${plansPath(tripId)}/${planId}/keep`,
      name ? { name } : undefined,
      auth(accessToken)
    ),
  suggest: (tripId: string, input: SuggestPlanInput, accessToken?: string) =>
    api.post<SuggestedPlans, SuggestPlanInput>(
      `${plansPath(tripId)}/suggest`,
      input,
      { ...auth(accessToken), timeout: SUGGEST_TIMEOUT_MS }
    ),
};

export async function findAssistantRequest(tripId: string, requestId: string) {
  for (let page = 1; ; page++) {
    const result = await assistantApi.requests(tripId, undefined, page);
    const request = result.requests.find(item => item.id === requestId);
    if (request || result.requests.length < result.pageSize) return request;
  }
}

export async function listAssistantRequests(tripId: string) {
  const requests: SystemRequest[] = [];
  for (let page = 1; ; page++) {
    const result = await assistantApi.requests(tripId, undefined, page);
    requests.push(...result.requests);
    if (result.requests.length < result.pageSize) return requests;
  }
}
