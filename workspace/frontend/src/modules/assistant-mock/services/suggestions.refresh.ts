'use client';

import type { AssistantSuggestions } from '../types';

import { useCallback } from 'react';

import { useQueryClient } from '@tanstack/react-query';

import { assistantApi } from './assistant.api';

/**
 * Reads again what a change to the nhóm can make mất hiệu lực (UC-07-0001 1.2):
 * the trip's lists, and the result on screen, which is otherwise kept until a
 * reload.
 */
export const useRefreshSuggestions = (tripId: string) => {
  const client = useQueryClient();
  return useCallback(async () => {
    void client.invalidateQueries({ queryKey: ['trips', tripId] });
    const shown = { queryKey: ['assistant-result', tripId] };
    const ids = client
      .getQueriesData<null | AssistantSuggestions>(shown)
      .flatMap(([, result]) => result?.plans.map(plan => plan.id) ?? []);
    const read = await Promise.allSettled(
      ids.map(id => assistantApi.getPlan(tripId, id))
    );
    const old = new Set(
      read.flatMap(answer =>
        answer.status === 'fulfilled' && answer.value.invalidated
          ? [answer.value.id]
          : []
      )
    );
    if (!old.size) return;
    client.setQueriesData<null | AssistantSuggestions>(
      shown,
      result =>
        result && {
          ...result,
          plans: result.plans.map(plan =>
            old.has(plan.id) ? { ...plan, invalidated: true } : plan
          ),
        }
    );
  }, [client, tripId]);
};
