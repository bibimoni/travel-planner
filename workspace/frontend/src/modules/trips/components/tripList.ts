import type { TripSummary } from '@/modules/trips/types';

import { daysFromToday } from '@/shared/lib/format';

import { STATE_FILTERS, type StateFilter } from './tripStatus';

/** An archived chuyến đi is read-only, so the list keeps it with the ended ones. */
export const isOver = (trip: Pick<TripSummary, 'status' | 'archived'>) =>
  trip.archived || trip.status === 'ended';

export const matchesState = (trip: TripSummary, state: StateFilter) => {
  if (state === 'all') return true;
  return state === (isOver(trip) ? 'ended' : trip.status);
};

export const countByState = (trips: TripSummary[]) =>
  Object.fromEntries(
    STATE_FILTERS.map(f => [
      f.value,
      trips.filter(t => matchesState(t, f.value)).length,
    ])
  ) as Record<StateFilter, number>;

/** Still being planned although its last day is behind us: it needs new dates. */
export const datesPassed = (
  trip: Pick<TripSummary, 'status' | 'endDate' | 'archived' | 'startDate'>
) => {
  const last = trip.endDate ?? trip.startDate;
  return (
    trip.status === 'planning' &&
    !trip.archived &&
    !!last &&
    daysFromToday(last) < 0
  );
};

const ORDER: Record<TripSummary['status'], number> = {
  ended: 3,
  ongoing: 0,
  planning: 2,
  not_started: 1,
};

/** Without a date sorts last. */
const byStart = (a: TripSummary, b: TripSummary) =>
  (a.startDate ?? '9999').localeCompare(b.startDate ?? '9999');

/**
 * Open trips: the one under way first, then the nearest,
 * and those whose dates have passed at the end. Ended trips: latest first.
 */
export const groupTrips = (trips: TripSummary[]) => ({
  over: trips
    .filter(isOver)
    .sort((a, b) =>
      (b.endDate ?? b.startDate ?? b.lastActivityAt).localeCompare(
        a.endDate ?? a.startDate ?? a.lastActivityAt
      )
    ),
  open: trips
    .filter(t => !isOver(t))
    .sort(
      (a, b) =>
        ORDER[a.status] - ORDER[b.status] ||
        Number(datesPassed(a)) - Number(datesPassed(b)) ||
        byStart(a, b)
    ),
});
