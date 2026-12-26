import { it, vi, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { render, screen, cleanup } from '@testing-library/react';

import { GinMapTab } from './GinMapTab';

vi.mock('next/dynamic', () => ({ default: () => () => null }));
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

afterEach(cleanup);

it('draws the days with stops, each with its own hotels', async () => {
  render(<GinMapTab tripId='trip' onSelectPlan={vi.fn()} />);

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
