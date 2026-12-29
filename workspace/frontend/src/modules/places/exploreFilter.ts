import type { MapPlace } from '@/modules/assistant-mock/types';

/** Minutes of the day; a place counts when it is open for half an hour of it. */
const PERIODS = {
  morning: [5 * 60, 12 * 60],
  evening: [18 * 60, 30 * 60],
  afternoon: [12 * 60, 18 * 60],
} as const;
const LONG_ENOUGH = 30;

export type OpenAt = 'any' | keyof typeof PERIODS;
export type SortBy = 'name' | 'short';

export type ExploreFilter = {
  q: string;
  sort: SortBy;
  /** Only the places I already chose for the trip. */
  mine: boolean;
  openAt: OpenAt;
  category: null | string;
  /** Tỉnh, thành phố; null is the whole country. */
  province: null | string;
};

export const NO_FILTER: ExploreFilter = {
  q: '',
  mine: false,
  sort: 'name',
  openAt: 'any',
  category: null,
  province: null,
};

/** Sorting hides nothing, so it is not something to clear. */
export const isFiltering = (f: ExploreFilter) =>
  !!f.q.trim() ||
  f.mine ||
  f.openAt !== 'any' ||
  f.category !== null ||
  f.province !== null;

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
  short: (a, b) => (a.visitMinutes ?? Infinity) - (b.visitMinutes ?? Infinity),
};

/** Every condition but the kind and the province, whose counts depend on the rest. */
export const matching = (
  places: MapPlace[],
  filter: Omit<ExploreFilter, 'category' | 'province'>,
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

export const inCategory = (place: MapPlace, category: null | string) =>
  category === null || (place.category ?? '') === category;

export const inProvince = (place: MapPlace, province: null | string) =>
  province === null || place.province === province;

/** Every province with places to visit, the ones with the most first. */
export const provincesOf = (places: MapPlace[]) => {
  const by = new Map<string, number>();
  for (const p of places)
    if (!p.base && p.province)
      by.set(p.province, (by.get(p.province) ?? 0) + 1);
  return [...by]
    .sort(([a, x], [b, y]) => y - x || a.localeCompare(b, 'vi'))
    .map(([province]) => province);
};
