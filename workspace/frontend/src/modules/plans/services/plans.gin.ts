import type { Plan, PlanItem } from '@/modules/assistant-mock/types';
import type { PlanDetail, ItineraryStop } from '@/modules/plans/types';

import { formatVnd } from '@/shared/lib/format';
import { categoryLabel } from '@/modules/assistant-mock/planView';

/** "08:00" of a time from Gin, which always writes them on Vietnam's clock. */
export const clockOf = (iso: string) => iso.slice(11, 16);

export const toStop = (
  item: Omit<PlanItem, 'day'> & { phone?: string },
  day: number
): ItineraryStop => ({
  day,
  lat: item.lat,
  lon: item.lon,
  order: item.seq,
  phone: item.phone,
  cost: item.estCostVnd,
  placeId: item.placeId,
  placeName: item.placeName,
  id: `${day}:${item.placeId}`,
  time: clockOf(item.arriveAt),
  leaveTime: clockOf(item.departAt),
  detail: [
    categoryLabel(item.category),
    `rời đi ${clockOf(item.departAt)}`,
    item.estCostVnd ? formatVnd(item.estCostVnd) : 'Miễn phí',
  ]
    .filter(Boolean)
    .join(' · '),
});

const dateOf = (start: string, day: number) => {
  const date = new Date(`${start}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() + day - 1);
  return date.toISOString().slice(0, 10);
};

/** Gin computes no fit per member and no walking distance, so those stay out. */
export const toPlanDetail = (plan: Plan): PlanDetail => ({
  memberFit: [],
  totalCost: plan.totalCostVnd,
  invalidPlaces: (plan.invalidPlaces ?? []).map(place => place.name),
  days: plan.days.map(({ day, items }) => ({
    date: dateOf(plan.startDate, day),
    stops: items.map(item => toStop(item, day)),
  })),
  plan: {
    label: '',
    id: plan.id,
    title: plan.title,
    dayCount: plan.days.length,
    costPerPerson: plan.totalCostVnd,
    stopCount: plan.days.reduce((sum, { items }) => sum + items.length, 0),
    keptBy: {
      id: plan.keptBy ?? '',
      username: plan.keptByName ?? '',
      fullName: plan.keptByName ?? '',
    },
  },
});
