import type { Plan } from '@/modules/assistant-mock/types';

import { it, expect } from 'vitest';

import { toPlanDetail } from './plans.gin';

const item = {
  day: 1,
  lat: 21,
  lon: 105,
  estCostVnd: 0,
  placeName: 'Đền Ngọc Sơn',
  arriveAt: '2030-05-10T08:00:00+07:00',
  departAt: '2030-05-10T09:00:00+07:00',
};
const plan: Plan = {
  people: 4,
  id: 'plan',
  tripId: 'trip',
  status: 'kept',
  title: 'Phố cổ',
  endDate: '2030-05-10',
  totalCostVnd: 2_000_000,
  startDate: '2030-05-10',
  days: [
    {
      day: 1,
      items: [
        { ...item, seq: 1, placeId: 'free' },
        { ...item, seq: 2, feeUnknown: true, placeId: 'unknown' },
      ],
    },
  ],
};

it('shares the cost of the whole nhóm when the server sends none per person', () => {
  expect(toPlanDetail(plan).totalCost).toBe(500_000);
  expect(toPlanDetail(plan).plan.costPerPerson).toBe(500_000);
  expect(
    toPlanDetail({ ...plan, costPerPersonVnd: 600_000 }).plan.costPerPerson
  ).toBe(600_000);
});

it('does not call an unknown fee free', () => {
  const [free, unknown] = toPlanDetail(plan).days[0]!.stops;
  expect(free!.detail).toContain('Miễn phí');
  expect(unknown!.detail).toContain('Chưa rõ giá vé');
});
