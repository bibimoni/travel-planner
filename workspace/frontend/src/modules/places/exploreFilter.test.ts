import { it, expect, describe } from 'vitest';

import { matching, NO_FILTER, provincesOf } from './exploreFilter';

const place = (
  id: string,
  province: string,
  visitMinutes: number,
  open: number[]
) => ({
  id,
  lat: 21,
  name: id,
  province,
  lon: 105,
  visitMinutes,
  windows: [{ openMinute: open[0]! * 60, closeMinute: open[1]! * 60 }],
});
const PLACES = [
  place('Đền xa', 'Đà Nẵng', 30, [8, 17]),
  place('Chợ đêm', 'Hà Nội', 60, [18, 23]),
  place('Bảo tàng', 'Hà Nội', 45, [8, 18.25]),
];
const ids = (change: Partial<typeof NO_FILTER>, chosen = new Set<string>()) =>
  matching(PLACES, { ...NO_FILTER, ...change }, chosen).map(p => p.id);

describe('matching', () => {
  it('orders by name or length of visit', () => {
    expect(ids({ sort: 'short' })).toEqual(['Đền xa', 'Bảo tàng', 'Chợ đêm']);
    expect(ids({})).toEqual(['Bảo tàng', 'Chợ đêm', 'Đền xa']);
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

it('lists provinces with places to visit, the fullest first', () => {
  const hotel = { ...PLACES[0]!, base: true, province: 'Huế' };
  expect(provincesOf([hotel, ...PLACES])).toEqual(['Hà Nội', 'Đà Nẵng']);
});
