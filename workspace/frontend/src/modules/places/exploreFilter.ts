import type { MapPlace } from '@/modules/assistant-mock/types';

import { distanceMetres } from '@/modules/assistant-mock/planView';

/** Middle of the lake: the landmark everyone in this area knows. */
export const HO_GUOM = { lat: 21.0287, lon: 105.8523 };

/** Minutes of the day; a place counts when it is open for half an hour of it. */
const PERIODS = {
  morning: [5 * 60, 12 * 60],
  evening: [18 * 60, 30 * 60],
  afternoon: [12 * 60, 18 * 60],
} as const;
const LONG_ENOUGH = 30;

export type OpenAt = 'any' | keyof typeof PERIODS;
export type SortBy = 'near' | 'name' | 'short';

export type ExploreFilter = {
  q: string;
  sort: SortBy;
  /** Only the places I already chose for the trip. */
  mine: boolean;
  openAt: OpenAt;
  category: null | string;
};

export const NO_FILTER: ExploreFilter = {
  q: '',
  mine: false,
  sort: 'near',
  openAt: 'any',
  category: null,
};

/** Sorting hides nothing, so it is not something to clear. */
export const isFiltering = (f: ExploreFilter) =>
  !!f.q.trim() || f.mine || f.openAt !== 'any' || f.category !== null;

const fold = (text: string) =>
  text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').replace(/đ/g, 'd');

const openDuring = (place: MapPlace, openAt: OpenAt) => {
  if (openAt === 'any') return true;
  const [from, to] = PERIODS[openAt];
  return !!place.windows?.some(
    w =>
      Math.min(w.closeMinute, to) - Math.max(w.openMinute, from) >= LONG_ENOUGH
  );
};

const ORDER: Record<SortBy, (a: MapPlace, b: MapPlace) => number> = {
  name: (a, b) => a.name.localeCompare(b.name, 'vi'),
  near: (a, b) => distanceMetres(HO_GUOM, a) - distanceMetres(HO_GUOM, b),
  short: (a, b) => (a.visitMinutes ?? Infinity) - (b.visitMinutes ?? Infinity),
};

/** Every condition but the kind of place, whose counts depend on the rest. */
export const matching = (
  places: MapPlace[],
  filter: Omit<ExploreFilter, 'category'>,
  chosen: { has: (id: string) => boolean }
) => {
  const q = fold(filter.q.trim());
  return places
    .filter(
      p =>
        !p.base &&
        fold(p.name).includes(q) &&
        openDuring(p, filter.openAt) &&
        (!filter.mine || chosen.has(p.id))
    )
    .sort(ORDER[filter.sort]);
};
