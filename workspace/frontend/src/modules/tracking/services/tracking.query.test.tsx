import type { ReactNode } from 'react';

import { it, expect, afterEach } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { wireDay, wireStop } from '@/tests/fixtures';
import { makeQueryClient } from '@/shared/lib/queryClient';

import { liveKey, useAlternatives } from './tracking.query';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}`;

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

it('does not invalidate /live after a successful alternative preview', async () => {
  serveGin({
    [`QUERY ${base}/adjustments/alternatives`]: () => ({
      data: {
        plan_id: 'plan-1',
        alternatives: [
          {
            day: 2,
            seq: 1,
            kind: 'drop',
            revision: 'rev-1',
            cost_delta_vnd: 0,
            place_id: 'ngoc-son',
            summary: 'Bỏ Đền Ngọc Sơn',
            stops: [wireStop(2, 2, 'bat-dan', 'Phố Bát Đàn')],
            changes: [{ kind: 'drop', text: 'Bỏ Đền Ngọc Sơn' }],
          },
        ],
      },
    }),
  });
  const client = makeQueryClient();
  client.setQueryData(liveKey(tripId), {
    adjustments: [],
    planId: 'plan-1',
    days: [wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")])],
    settings: { gps: false, hints: true, radiusM: 100, remindMinutes: 15 },
  });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  const { result } = renderHook(() => useAlternatives(tripId), { wrapper });

  await act(async () => {
    await result.current.mutateAsync({
      reason: 'late',
      planId: 'plan-1',
      stop: {
        day: 2,
        order: 1,
        detail: '',
        time: '08:00',
        id: '2:ngoc-son',
        placeName: 'Đền Ngọc Sơn',
      },
    });
  });

  expect(client.getQueryState(liveKey(tripId))?.isInvalidated).toBe(false);
});
