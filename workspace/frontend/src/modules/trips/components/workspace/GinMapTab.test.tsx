import { it, vi, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, cleanup } from '@testing-library/react';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { StubMap, wireLeg, drawnLegs } from '@/tests/pathsStub';

import { GinMapTab } from './GinMapTab';

vi.mock('next/dynamic', () => ({ default: () => StubMap }));
vi.mock('@/modules/assistant-mock/useMapPlaces', () => ({
  useMapPlaces: () => ({
    data: [
      { lat: 1, lon: 1, base: true, id: 'other', name: 'Khách sạn Nơi khác' },
      { lat: 1, lon: 1, id: 'hn', base: true, name: 'Khách sạn Hà Nội' },
      { lat: 1, lon: 1, id: 'dn', base: true, name: 'Khách sạn Đà Nẵng' },
    ],
  }),
}));
const day = (number: number, startBase: string, endBase: string) => ({
  endBase,
  startBase,
  day: number,
  items: [
    {
      seq: 1,
      lat: 1,
      lon: 1,
      day: number,
      estCostVnd: 0,
      placeId: `p${number}`,
      placeName: `Điểm ${number}`,
      arriveAt: '2030-05-10T08:00:00+07:00',
      departAt: '2030-05-10T09:00:00+07:00',
    },
  ],
});
vi.mock('@/modules/assistant-mock/components/AssistantPlanResults', () => ({
  useAssistantKeptPlans: () => ({
    data: [
      {
        id: 'plan',
        title: 'Dài ngày',
        startDate: '2030-05-10',
        days: [
          { ...day(1, 'hn', 'hn'), items: [] },
          day(2, 'hn', 'dn'),
          day(3, 'dn', 'dn'),
        ],
      },
    ],
  }),
}));

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const route = `GET /trips/${tripId}/plans/plan/paths`;
const caption = /chỉ minh hoạ thứ tự đi/;

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  cleanup();
  http.defaults.adapter = previousAdapter;
});

const show = (id = tripId) =>
  render(
    <QueryClientProvider client={makeQueryClient()}>
      <GinMapTab tripId={id} onSelectPlan={vi.fn()} />
    </QueryClientProvider>
  );

it('draws the days with stops, each with its own hotels', async () => {
  show('trip');
  expect(screen.getAllByRole('tab').map(tab => tab.textContent)).toEqual([
    'Ngày 2',
    'Ngày 3',
  ]);
  expect(screen.getByText('Khách sạn Hà Nội')).toBeTruthy();
  expect(screen.getByText('Khách sạn Đà Nẵng')).toBeTruthy();

  await userEvent.click(screen.getByRole('tab', { name: 'Ngày 3' }));

  expect(screen.queryByText('Khách sạn Hà Nội')).toBeNull();
  expect(screen.getAllByText('Khách sạn Đà Nẵng')).toHaveLength(2);
});

it('gives the map the chặng of the chosen day, found by its number', async () => {
  serveGin({
    [route]: () => ({
      data: {
        plan_id: 'plan',
        days: [
          { day: 1, legs: [] },
          { day: 2, legs: [wireLeg(21.001)] },
          { day: 3, legs: [wireLeg(21.003)] },
        ],
      },
    }),
  });
  show();
  // Until the paths are there the line is today's straight one.
  expect(drawnLegs()).toBeUndefined();
  expect(screen.getByText(caption)).toBeTruthy();

  await vi.waitFor(() =>
    expect(drawnLegs()).toMatchObject([
      {
        straight: false,
        fromPlaceId: 'a',
        path: [
          [21.001, 105.8],
          [21.002, 105.9],
        ],
      },
    ])
  );
  expect(screen.queryByText(caption)).toBeNull();

  await userEvent.click(screen.getByRole('tab', { name: 'Ngày 3' }));
  expect(drawnLegs()![0]!.path[0]).toEqual([21.003, 105.8]);
});

it('keeps the caption when a chặng is straight', async () => {
  serveGin({
    [route]: () => ({
      data: {
        plan_id: 'plan',
        days: [{ day: 2, legs: [wireLeg(21), wireLeg(22, true)] }],
      },
    }),
  });
  show();
  await vi.waitFor(() => expect(drawnLegs()).toHaveLength(2));
  expect(screen.getByText(caption)).toBeTruthy();
});

it('draws the straight line and says so when the paths cannot be read', async () => {
  const { sent } = serveGin({
    [route]: () => ({
      status: 404,
      body: { success: false, message: 'Không có', code: 'PLAN_NOT_FOUND' },
    }),
  });
  show();
  await vi.waitFor(() =>
    expect(sent('GET', `/trips/${tripId}/plans/plan/paths`)).toHaveLength(1)
  );
  expect(drawnLegs()).toBeUndefined();
  expect(screen.getByText(caption)).toBeTruthy();
  expect(screen.getByText('Điểm 2')).toBeTruthy();
});
