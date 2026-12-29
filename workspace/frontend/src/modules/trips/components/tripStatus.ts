import type { TripSummary } from '@/modules/trips/types';

import { daysFromToday } from '@/shared/lib/format';

export type StatusTone = 'tint' | 'warning' | 'success' | 'secondary';

/** The list filters by the four states of a chuyến đi (UC-05-0003 2.1). */
export const STATE_FILTERS = [
  { value: 'all', label: 'Tất cả' },
  { value: 'planning', label: 'Đang lên kế hoạch' },
  { value: 'not_started', label: 'Chưa bắt đầu' },
  { value: 'ongoing', label: 'Đang diễn ra' },
  { value: 'ended', label: 'Đã kết thúc' },
] as const;

export type StateFilter = (typeof STATE_FILTERS)[number]['value'];

/** Label + tone for a trip's state (CONTEXT.md: Chuyến đi states). */
export const tripStatus = (
  trip: Pick<
    TripSummary,
    'status' | 'members' | 'startDate' | 'myDeclaration' | 'confirmedCount'
  >
): { label: string; tone: StatusTone } => {
  switch (trip.status) {
    case 'ended':
      return { tone: 'secondary', label: 'Đã kết thúc' };
    case 'ongoing':
      return { tone: 'success', label: 'Đang diễn ra' };
    case 'not_started': {
      const days = trip.startDate ? daysFromToday(trip.startDate) : null;
      return {
        tone: 'tint',
        label:
          days !== null && days > 0
            ? `Chưa bắt đầu · còn ${days} ngày`
            : 'Chưa bắt đầu',
      };
    }
    default:
      return { tone: 'warning', label: 'Đang lên kế hoạch' };
  }
};

/**
 * Why "Gợi ý phương án" is not available yet, or null when it is: every member
 * has to confirm their khai báo first.
 */
export const suggestBlocker = (
  trip: Pick<TripSummary, 'members' | 'confirmedCount'>
) => {
  const missing = trip.members.length - trip.confirmedCount;
  return missing > 0
    ? `Còn ${missing} thành viên chưa xác nhận khai báo nên chưa gợi ý phương án được.`
    : null;
};

/** "2/3 đã khai báo · Chờ bạn" for trips still collecting declarations. */
export const declarationLine = (
  trip: Pick<
    TripSummary,
    'status' | 'members' | 'myDeclaration' | 'confirmedCount'
  >
) => {
  if (trip.status !== 'planning') return null;
  const line = `${trip.confirmedCount}/${trip.members.length} đã khai báo`;
  return trip.myDeclaration === 'confirmed' ? line : `${line} · Chờ bạn`;
};
