import type { Plan, AssistantSuggestions } from '../types';

import { ApiError } from '@/shared/lib/api';

import { planIdsFromToolResult } from './assistant.runner';
import { assistantApi, listAssistantRequests } from './assistant.api';

/** Browser storage keys, per person and chuyến đi (like `ht_arrived`). */
const solverKey = (userId: string, tripId: string) =>
  `ht_solver_suggestions:${userId}:${tripId}`;
const hiddenKey = (userId: string, tripId: string) =>
  `ht_suggestions_hidden:${userId}:${tripId}`;

type Stored = { at: number; ids: string[] };
type Hidden = { ids: string[] };

const read = <T>(key: string): T | null => {
  try {
    return JSON.parse(localStorage.getItem(key) ?? 'null') as T | null;
  } catch {
    return null;
  }
};

const write = (key: string, value: unknown) => {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // Without storage the answer on screen still works; a reload just cannot rebuild it.
  }
};

export const rememberSolverSuggestions = (
  userId: string,
  tripId: string,
  ids: string[]
) => {
  const stored: Stored = { ids, at: Date.now() };
  write(solverKey(userId, tripId), stored);
};

/** Hiding the shown plans keeps them hidden across reloads; a new answer has new ids. */
export const hideSuggestions = (
  userId: string,
  tripId: string,
  planIds: string[]
) => {
  const hidden: Hidden = { ids: planIds };
  write(hiddenKey(userId, tripId), hidden);
};

type Suggestion = {
  at: number;
  plans: Plan[];
  answer: string;
};

const aiSuggestion = async (tripId: string): Promise<null | Suggestion> => {
  const requests = await listAssistantRequests(tripId);
  requests.sort((a, b) => b.createdAt.localeCompare(a.createdAt));
  for (const request of requests) {
    const ids = [
      ...new Set(
        (request.toolCalls ?? []).flatMap(call =>
          call.toolName === 'suggest_itinerary'
            ? [...planIdsFromToolResult(call.result)]
            : []
        )
      ),
    ];
    if (!ids.length) continue;
    // The newest request with plans owns the answer, even when none of its plans is left.
    return {
      answer: request.answer ?? '',
      at: Date.parse(request.createdAt),
      plans: await plansById(tripId, ids),
    };
  }
  return null;
};

/** Answers that mean a plan is gone or not for this reader: drop it quietly. */
const GONE_STATUSES = new Set([403, 404, 409]);

const plansById = async (tripId: string, ids: string[]) => {
  const found = await Promise.allSettled(
    ids.map(id => assistantApi.getPlan(tripId, id))
  );
  const plans: Plan[] = [];
  for (const result of found) {
    if (result.status === 'fulfilled') {
      if (result.value.status === 'suggested') plans.push(result.value);
      continue;
    }
    // A plan kept, deleted or refused since the answer is simply not offered again;
    // anything else (429, 5xx, network) must fail the restore so it can be tried again.
    if (!GONE_STATUSES.has(ApiError.from(result.reason).status))
      throw result.reason;
  }
  return plans;
};

const solverSuggestion = async (
  tripId: string,
  userId: string
): Promise<null | Suggestion> => {
  const stored = read<Stored>(solverKey(userId, tripId));
  if (!stored || !Array.isArray(stored.ids) || !stored.ids.length) return null;
  return {
    answer: '',
    at: stored.at,
    plans: await plansById(tripId, stored.ids),
  };
};

/**
 * The member's latest suggestion, rebuilt after a reload from their own request
 * history and from the ids the browser remembered for the solver's last answer.
 */
export async function restoreSuggestions(
  tripId: string,
  userId: string
): Promise<null | AssistantSuggestions> {
  const [ai, solver] = await Promise.all([
    aiSuggestion(tripId),
    solverSuggestion(tripId, userId),
  ]);
  const latest = solver && (!ai || solver.at >= ai.at) ? solver : ai;
  if (!latest?.plans.length) return null;
  const hidden = read<Hidden>(hiddenKey(userId, tripId));
  if (
    hidden &&
    Array.isArray(hidden.ids) &&
    latest.plans.every(plan => hidden.ids.includes(plan.id))
  )
    return null;
  return { plans: latest.plans, answer: latest.answer };
}
