import { it, vi, expect, afterEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { StubMap, wireLeg, drawnLegs } from '@/tests/pathsStub';

import { GinPlanDetail } from './GinPlanDetail';

vi.mock('next/dynamic', () => ({ default: () => StubMap }));
vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useSearchParams: () => new URLSearchParams(),
}));
vi.mock('../useMapPlaces', () => ({ useMapPlaces: () => ({ data: [] }) }));

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}/plans/plan-1`;

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

it('draws the day along its chặng and keeps only the note on distances', async () => {
  serveGin({
    [`GET /trips/${tripId}`]: () => ({ data: { id: tripId } }),
    [`GET ${base}/paths`]: () => ({
      data: { days: [{ day: 1, legs: [wireLeg(21)] }] },
    }),
    [`GET ${base}`]: () => ({
      data: {
        id: 'plan-1',
        total_cost_vnd: 0,
        status: 'suggested',
        end_date: '2030-05-10',
        start_date: '2030-05-10',
        days: [
          {
            day: 1,
            items: [
              {
                seq: 1,
                lat: 21,
                lon: 105.8,
                place_id: 'a',
                est_cost_vnd: 0,
                place_name: 'Văn Miếu',
                arrive_at: '2030-05-10T08:00:00+07:00',
                depart_at: '2030-05-10T09:00:00+07:00',
              },
            ],
          },
        ],
      },
    }),
  });

  render(
    <QueryClientProvider client={makeQueryClient()}>
      <GinPlanDetail tripId={tripId} planId='plan-1' />
    </QueryClientProvider>
  );

  await vi.waitFor(() => expect(drawnLegs()).toHaveLength(1));
  expect(
    screen.getByText('Khoảng cách tính theo đường chim bay.')
  ).toBeTruthy();
  expect(screen.queryByText(/chỉ minh hoạ thứ tự đi/)).toBeNull();
});
