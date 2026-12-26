import { it, expect, describe } from 'vitest';

import { HO_GUOM, matching, NO_FILTER } from './exploreFilter';

const place = (
  id: string,
  step: number,
  visitMinutes: number,
  open: number[]
) => ({
  id,
  name: id,
  visitMinutes,
  lon: HO_GUOM.lon,
  lat: HO_GUOM.lat + step / 1000,
  windows: [{ openMinute: open[0]! * 60, closeMinute: open[1]! * 60 }],
});
const PLACES = [
  place('Đền xa', 9, 30, [8, 17]),
  place('Chợ đêm', 1, 60, [18, 23]),
  place('Bảo tàng', 4, 45, [8, 18.25]),
];
const ids = (change: Partial<typeof NO_FILTER>, chosen = new Set<string>()) =>
  matching(PLACES, { ...NO_FILTER, ...change }, chosen).map(p => p.id);

describe('matching', () => {
  it('orders by distance, length of visit or name', () => {
    expect(ids({})).toEqual(['Chợ đêm', 'Bảo tàng', 'Đền xa']);
    expect(ids({ sort: 'short' })).toEqual(['Đền xa', 'Bảo tàng', 'Chợ đêm']);
    expect(ids({ sort: 'name' })).toEqual(['Bảo tàng', 'Chợ đêm', 'Đền xa']);
  });

  it('counts a place as open only when there is time to visit', () => {
    expect(ids({ openAt: 'evening' })).toEqual(['Chợ đêm']);
    expect(ids({ openAt: 'morning' })).toEqual(['Bảo tàng', 'Đền xa']);
  });

  it('searches without accents and can keep only my choices', () => {
    expect(ids({ q: ' den ' })).toEqual(['Đền xa']);
    expect(ids({ mine: true }, new Set(['Bảo tàng']))).toEqual(['Bảo tàng']);
  });
});
