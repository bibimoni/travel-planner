import type { Plan, AssistantSuggestions } from '../types';

import { ApiError } from '@/shared/lib/api';

import { planIdsFromToolResult } from './assistant.runner';
import { assistantApi, listAssistantRequests } from './assistant.api';

/** The last solver answer's plan ids, kept in this browser like `ht_arrived` does. */
const solverKey = (userId: string, tripId: string) =>
  `ht_solver_suggestions:${userId}:${tripId}`;

type Stored = { at: number; ids: string[] };

export const rememberSolverSuggestions = (
  userId: string,
  tripId: string,
  ids: string[]
) => {
  try {
    const stored: Stored = { ids, at: Date.now() };
    localStorage.setItem(solverKey(userId, tripId), JSON.stringify(stored));
  } catch {
    // Without storage the answer on screen still works; a reload just cannot rebuild it.
  }
};

const readSolverSuggestions = (userId: string, tripId: string) => {
  try {
    const stored = JSON.parse(
      localStorage.getItem(solverKey(userId, tripId)) ?? 'null'
    ) as null | Stored;
    return stored && Array.isArray(stored.ids) ? stored : null;
  } catch {
    return null;
  }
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
    const plans = await plansById(tripId, ids);
    return plans.length
      ? {
          plans,
          answer: request.answer ?? '',
          at: Date.parse(request.createdAt),
        }
      : null;
  }
  return null;
};

/** A plan kept, deleted or refused since the answer is simply not offered again. */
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
    const status = ApiError.from(result.reason).status;
    // A service failure must fail the restore, so a later mount can try again.
    if (!(status >= 400 && status < 500)) throw result.reason;
  }
  return plans;
};

const solverSuggestion = async (
  tripId: string,
  userId: string
): Promise<null | Suggestion> => {
  const stored = readSolverSuggestions(userId, tripId);
  if (!stored?.ids.length) return null;
  const plans = await plansById(tripId, stored.ids);
  return plans.length ? { plans, answer: '', at: stored.at } : null;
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
  return latest ? { plans: latest.plans, answer: latest.answer } : null;
}
