import type { AssistantSuggestions } from '../types';

import { planIdsFromToolResult } from './assistant.runner';
import { assistantApi, listAssistantRequests } from './assistant.api';

const hiddenKey = (tripId: string) => `harmotrek.hidden-suggestion.${tripId}`;

/** "Ẩn": the same plans stay hidden after a reload. */
export const hideSuggestions = (tripId: string, result: AssistantSuggestions) =>
  localStorage.setItem(hiddenKey(tripId), result.plans[0]?.id ?? '');

/**
 * The member's latest suggestion, rebuilt from their own request history so a
 * reload does not lose plans the server still holds.
 */
export async function restoreSuggestions(
  tripId: string
): Promise<null | AssistantSuggestions> {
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
    if (ids.includes(localStorage.getItem(hiddenKey(tripId)) ?? ''))
      return null;
    const found = await Promise.allSettled(
      ids.map(id => assistantApi.getPlan(tripId, id))
    );
    const plans = found.flatMap(x =>
      x.status === 'fulfilled' ? [x.value] : []
    );
    return plans.length ? { plans, answer: request.answer ?? '' } : null;
  }
  return null;
}
