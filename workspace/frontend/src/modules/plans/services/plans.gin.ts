import type { Plan, PlanItem } from '@/modules/assistant-mock/types';
import type {
  MemberFit,
  PlanDetail,
  ItineraryStop,
} from '@/modules/plans/types';

import { toUser } from '@/modules/trips/services/invites.gin';
import { feeText, categoryLabel } from '@/modules/assistant-mock/planView';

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
    feeText(item),
  ]
    .filter(Boolean)
    .join(' · '),
});

const dateOf = (start: string, day: number) => {
  const date = new Date(`${start}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() + day - 1);
  return date.toISOString().slice(0, 10);
};

/** Every day of the plan's dates: Gin leaves out a day without stops. */
const planDays = (plan: Plan): PlanDetail['days'] => {
  const days: PlanDetail['days'] = [];
  for (
    let day = 1, date = plan.startDate;
    date <= plan.endDate;
    date = dateOf(plan.startDate, ++day)
  ) {
    const items = plan.days.find(d => d.day === day)?.items ?? [];
    days.push({ date, stops: items.map(item => toStop(item, day)) });
  }
  return days;
};

/** The declared wishes a plan meets, of the others only the shared ones. */
export const toMemberFit = (fits: Plan['fits'] = []): MemberFit[] =>
  fits.map(({ met, total, ...person }) => ({
    user: toUser(person),
    score: total ? Math.round((met / total) * 100) : null,
    note: total
      ? `Đáp ứng ${met}/${total} mong muốn đã khai`
      : 'Chưa có mục nào để so',
  }));

const costPerPerson = (plan: Plan) =>
  plan.costPerPersonVnd ?? Math.round(plan.totalCostVnd / (plan.people || 1));

/** Gin computes no fit for the whole nhóm and no walking distance, so those stay out. */
export const toPlanDetail = (plan: Plan): PlanDetail => ({
  days: planDays(plan),
  totalCost: costPerPerson(plan),
  memberFit: toMemberFit(plan.fits),
  invalidPlaces: (plan.invalidPlaces ?? []).map(place => place.name),
  plan: {
    label: '',
    id: plan.id,
    title: plan.title,
    dayCount: planDays(plan).length,
    costPerPerson: costPerPerson(plan),
    stopCount: plan.days.reduce((sum, { items }) => sum + items.length, 0),
    keptBy: {
      id: plan.keptBy ?? '',
      username: plan.keptByName ?? '',
      fullName: plan.keptByName ?? '',
    },
  },
});
