import type { Plan } from '../types';

import { it, expect, afterEach } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';

import { useKeepAssistantPlan } from './AssistantPlanResults';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

it('keeps the fit on screen when a phương án is giữ', async () => {
  serveGin({
    [`POST /trips/${tripId}/plans/plan-a/keep`]: () => ({
      data: { days: [], id: 'plan-a', status: 'kept', trip_id: tripId },
    }),
  });
  const client = makeQueryClient();
  const key = ['trips', tripId, 'assistant-plan', 'plan-a'];
  client.setQueryData(key, {
    id: 'plan-a',
    status: 'suggested',
    costPerPersonVnd: 500000,
    fits: [{ met: 1, total: 2, userId: 'u-an', displayName: 'An' }],
  });
  const { result } = renderHook(() => useKeepAssistantPlan(tripId), {
    wrapper: ({ children }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  });

  await act(() => result.current('plan-a', ''));

  const plan = client.getQueryData<Plan>(key);
  expect(plan).toMatchObject({ status: 'kept', costPerPersonVnd: 500000 });
  expect(plan?.fits).toHaveLength(1);
  expect(client.getQueryState(key)?.isInvalidated).toBe(true);
});
