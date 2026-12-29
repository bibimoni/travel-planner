import type { ItineraryStop } from '@/modules/plans/types';

import { it, expect } from 'vitest';

import { diffStops, proposalTitle } from './stopDiff';

const stop = (placeId: string, time: string, cost = 0): ItineraryStop => ({
  time,
  cost,
  placeId,
  order: 1,
  detail: '',
  id: `1:${placeId}`,
  placeName: placeId.toUpperCase(),
});

it('shows a replaced stop as one out and one in, with the cost', () => {
  const diff = diffStops(
    [stop('a', '08:00'), stop('b', '10:00', 20_000)],
    [stop('a', '08:00'), stop('c', '10:15', 60_000)]
  );
  expect(diff).toEqual({
    costDelta: 40_000,
    changes: [
      { name: 'B', stopId: '1:b', time: '10:00', kind: 'remove' },
      { name: 'C', kind: 'add', time: '10:15' },
    ],
  });
  expect(proposalTitle('weather', diff)).toBe('Trời mưa: đổi B sang C');
});

it('shows kept stops that move with both times, and leaves the rest out', () => {
  const diff = diffStops(
    [stop('a', '08:00'), stop('b', '10:00'), stop('a', '12:00')],
    [stop('a', '08:00'), stop('b', '10:30'), stop('a', '12:30')]
  );
  expect(diff.changes).toEqual([
    { name: 'B', was: '10:00', kind: 'move', stopId: '1:b', time: '10:30' },
    { name: 'A', was: '12:00', kind: 'move', stopId: '1:a', time: '12:30' },
  ]);
  expect(proposalTitle('late', diff)).toBe('Cả nhóm đang trễ: dời giờ 2 điểm');
});

it('falls back to the reason when there is nothing to compare', () => {
  expect(proposalTitle('other')).toBe('Lý do khác');
});
