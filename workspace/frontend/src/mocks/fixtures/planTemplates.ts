import type { ItineraryDay } from '@/modules/plans/types';

import { PLACES } from './places';

type Slot = [placeId: string, time: string];

/** Plans HarmoTrek "proposes": a few distinct shapes (UC-07-0001 step 4). */
export const TEMPLATES: { fit: number; title: string; days: Slot[][] }[] = [
  {
    fit: 88,
    title: 'Di sản buổi sáng, cà phê buổi chiều',
    days: [
      [
        ['p-denngocson', '07:30'],
        ['p-caphetrung', '09:00'],
        ['p-bunchahm', '11:30'],
        ['p-nhatholon', '14:00'],
        ['p-nhahatlon', '16:00'],
        ['p-phodibo', '19:00'],
      ],
      [
        ['p-phobatdan', '08:00'],
        ['p-ouanchuong', '10:00'],
        ['p-muaroinuoc', '15:00'],
      ],
    ],
  },
  {
    fit: 81,
    title: 'Gọn trong thứ 7, hợp lịch của Linh Hà',
    days: [
      [
        ['p-denngocson', '07:30'],
        ['p-tharua', '08:30'],
        ['p-caphetrung', '09:30'],
        ['p-bunchahm', '11:30'],
        ['p-muaroinuoc', '18:30'],
        ['p-phodibo', '19:30'],
      ],
    ],
  },
  {
    fit: 77,
    title: 'Nhiều điểm trong nhà, ít đi bộ',
    days: [
      [
        ['p-nhahatlon', '09:00'],
        ['p-caphetrung', '10:30'],
        ['p-bunchahm', '12:00'],
        ['p-nhatholon', '14:30'],
      ],
      [
        ['p-muaroinuoc', '15:00'],
        ['p-anvatdinhliet', '18:00'],
      ],
    ],
  },
];

const toMinutes = (t: string) =>
  Number(t.slice(0, 2)) * 60 + Number(t.slice(3));
const fromMinutes = (m: number) =>
  `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;

/** Build the day list of a template for the trip's dates (as many days as it has). */
export const buildDays = (
  slots: Slot[][],
  dates: string[],
  idPrefix: string
): ItineraryDay[] =>
  slots.slice(0, Math.max(1, dates.length)).map((day, di) => ({
    date: dates[di] ?? new Date().toISOString().slice(0, 10),
    stops: day.map(([pid, time], i) => {
      const place = PLACES.find(p => p.id === pid)!;
      return {
        time,
        order: i + 1,
        placeId: pid,
        cost: place.cost,
        mapX: place.mapX,
        mapY: place.mapY,
        phone: place.phone,
        placeName: place.name,
        imageUrl: place.imageUrl,
        id: `${idPrefix}-${di}-${i}`,
        detail: `${place.openLabel} · ${place.visitMinutes} phút`,
        leaveTime: fromMinutes(toMinutes(time) + place.visitMinutes),
      };
    }),
  }));

/** Walking distance (km) along the stops, from map positions. */
export const walkingKm = (days: ItineraryDay[]) =>
  Math.round(
    days.reduce(
      (sum, d) =>
        sum +
        d.stops.slice(1).reduce((s, st, i) => {
          const prev = d.stops[i]!;
          return (
            s +
            Math.hypot(
              (st.mapX ?? 0) - (prev.mapX ?? 0),
              (st.mapY ?? 0) - (prev.mapY ?? 0)
            ) *
              0.045
          );
        }, 0),
      0
    ) * 10
  ) / 10;
