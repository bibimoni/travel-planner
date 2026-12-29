import type { TripSummary } from '@/modules/trips/types';

import { it, expect } from 'vitest';

import { dateAfter } from '@/shared/lib/format';

import { homeFocus } from './homeFeed';

const trip = (id: string, start: null | number): TripSummary => ({
  id,
  name: id,
  members: [],
  coverUrl: null,
  archived: false,
  hasUnread: false,
  keptPlanCount: 0,
  myRole: 'leader',
  confirmedCount: 0,
  lastActivityAt: '',
  status: 'planning',
  myDeclaration: 'confirmed',
  startDate: start === null ? null : dateAfter(start),
  endDate: start === null ? null : dateAfter(start + 1),
});

it('features the next trip, not one whose dates have passed', () => {
  const past = trip('past', -5);
  expect(homeFocus([past, trip('next', 9)], []).featured?.id).toBe('next');
  expect(homeFocus([past, trip('undated', null)], []).featured?.id).toBe(
    'undated'
  );
  expect(homeFocus([past], []).featured?.id).toBe('past');
});
