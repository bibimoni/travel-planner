import { it, expect, describe, beforeEach } from 'vitest';

import {
  toLive,
  markArrived,
  readArrived,
  type WireLive,
  toAlternatives,
} from './tracking.gin';

const stop = {
  seq: 1,
  lat: 21.03,
  lon: 105.85,
  estCostVnd: 30000,
  placeId: 'ngoc-son',
  category: 'culture',
  phone: '024 3825 5450',
  placeName: 'Đền Ngọc Sơn',
  arriveAt: '2030-05-11T08:00:00+07:00',
  departAt: '2030-05-11T09:15:00+07:00',
};

const wire: WireLive = {
  today: 2,
  title: 'Phố cổ',
  planId: 'plan-1',
  status: 'in_progress',
  settings: { gps: false, hints: true, radiusM: 100, remindMinutes: 15 },
  days: [
    { day: 1, items: [], date: '2030-05-10' },
    { day: 2, items: [stop], date: '2030-05-11' },
  ],
  adjustments: [
    {
      day: 2,
      stops: [],
      id: 'adj-1',
      posted: false,
      reason: 'late',
      status: 'pending',
      date: '2030-05-11',
      createdAt: '2030-05-11T01:00:00Z',
      author: { userId: 'binh', displayName: 'Trần Bình' },
      changes: [{ kind: 'drop', text: 'Bỏ Đền Ngọc Sơn' }],
    },
  ],
};

describe('toLive', () => {
  it('counts days from zero and tells the time in Vietnam, wherever the device is', () => {
    const live = toLive(wire, []);

    expect(live.status).toBe('ongoing');
    expect(live.todayIndex).toBe(1);
    expect(live.days[1]!.stops[0]).toMatchObject({
      day: 2,
      order: 1,
      lat: 21.03,
      time: '08:00',
      leaveTime: '09:15',
      phone: '024 3825 5450',
      placeName: 'Đền Ngọc Sơn',
    });
  });

  it('has no today outside the plan', () => {
    expect(toLive({ ...wire, today: null }, []).todayIndex).toBe(-1);
  });

  it('keeps whether the hội thoại got the proposal', () => {
    expect(toLive(wire, []).adjustments[0]).toMatchObject({
      posted: false,
      scope: 'Ngày 2 · Thứ 7, 11/05',
      author: { id: 'binh', fullName: 'Trần Bình' },
      changes: [{ kind: 'remove', text: 'Bỏ Đền Ngọc Sơn' }],
    });
  });
});

describe('toAlternatives', () => {
  it('carries what Gin wants back when one is sent', () => {
    const { items } = toAlternatives({
      planId: 'plan-1',
      alternatives: [
        {
          day: 2,
          seq: 1,
          stops: [stop],
          kind: 'replace',
          placeId: 'hoa-lo',
          revision: 'rev-1',
          costDeltaVnd: -20000,
          summary: 'Thay Đền Ngọc Sơn bằng Hỏa Lò',
          changes: [{ text: 'Thay', kind: 'replace' }],
        },
      ],
    });

    expect(items[0]).toMatchObject({
      delta: '-20.000đ',
      detail: '08:00 Đền Ngọc Sơn',
      title: 'Thay Đền Ngọc Sơn bằng Hỏa Lò',
      choice: {
        day: 2,
        seq: 1,
        kind: 'replace',
        planId: 'plan-1',
        placeId: 'hoa-lo',
        revision: 'rev-1',
      },
    });
  });

  it('explains why nothing fits', () => {
    expect(
      toAlternatives({
        planId: 'plan-1',
        alternatives: [],
        conflicts: ['Hỏa Lò đã đóng cửa', 'Không có địa điểm nào gần đó'],
      }).explanation
    ).toBe(
      'Không có phương án nào phù hợp: Hỏa Lò đã đóng cửa; Không có địa điểm nào gần đó.'
    );
  });
});

describe('“đã đến” answers', () => {
  beforeEach(() => localStorage.clear());

  it('stay on the device, apart for each person and trip', () => {
    markArrived('binh', 'trip-1', '2:ngoc-son');
    markArrived('binh', 'trip-1', '2:ngoc-son');

    expect(readArrived('binh', 'trip-1')).toEqual(['2:ngoc-son']);
    expect(readArrived('an', 'trip-1')).toEqual([]);
    expect(readArrived('binh', 'trip-2')).toEqual([]);
  });
});
