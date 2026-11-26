import type { UserBrief, IsoDateTime } from '@/shared/types/domain';
import type { ItineraryDay, ItineraryStop } from '@/modules/plans/types';

/** Per-user tracking settings (UC-08-0002). Location never leaves the device. */
export type TrackingSettings = {
  gps: boolean;
  /** Offer alternatives when off schedule (UC-08-0001 4.1). */
  hints: boolean;
  radiusM: 50 | 100 | 300;
  remindMinutes: 10 | 15 | 30;
};

export const DEFAULT_TRACKING: TrackingSettings = {
  gps: true,
  hints: true,
  radiusM: 100,
  remindMinutes: 15,
};

export type AdjustmentReason =
  | 'late'
  | 'other'
  | 'tired'
  | 'closed'
  | 'weather';

/** Three states only; there is no "rejected" (UC-08-0004). */
export type AdjustmentStatus = 'pending' | 'applied' | 'expired';

export type AdjustmentChange = {
  text: string;
  kind: 'add' | 'move' | 'remove' | 'replace';
};

export type Adjustment = {
  id: string;
  date: string;
  /** "Từ 09:00 hôm nay, 4 điểm còn lại". */
  scope: string;
  author: UserBrief;
  note?: null | string;
  createdAt: IsoDateTime;
  /** Remaining stops of that day after the change. */
  stops: ItineraryStop[];
  reason: AdjustmentReason;
  status: AdjustmentStatus;
  changes: AdjustmentChange[];
  appliedBy?: null | UserBrief;
  appliedAt?: null | IsoDateTime;
};

/** A checked alternative for the remaining part, private to the sender (UC-08-0003 step 5). */
export type Alternative = {
  id: string;
  title: string;
  delta: string;
  detail: string;
  imageUrl: null | string;
  changes: AdjustmentChange[];
};

export type AlternativesResult = {
  scope: string;
  items: Alternative[];
  /** Why no alternative is possible, when `items` is empty. */
  explanation?: null | string;
};

export type LiveTrip = {
  planId: string;
  planLabel: string;
  planTitle: string;
  /** Stops I confirmed I reached (UC-08-0001 3.1). */
  arrived: string[];
  /** Index of today in `days`, or -1 when no day of the plan is today. */
  todayIndex: number;
  days: ItineraryDay[];
  adjustments: Adjustment[];
  settings: TrackingSettings;
};
