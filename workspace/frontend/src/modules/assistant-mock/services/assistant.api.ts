import type {
  Plan,
  MapPlace,
  SystemRequest,
  PlanParameters,
  SuggestPlanInput,
  SystemRequestList,
} from '../types';

import { api } from '@/shared/lib/api';

const requestsPath = (tripId: string) => `/trips/${tripId}/system-requests`;
const plansPath = (tripId: string) => `/trips/${tripId}/plans`;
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
  suggest: (tripId: string, input: SuggestPlanInput, accessToken: string) =>
    api.post<Plan, SuggestPlanInput>(
      `${plansPath(tripId)}/suggest`,
      input,
      auth(accessToken)
    ),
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
