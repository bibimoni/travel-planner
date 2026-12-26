import type { ItineraryDay, ItineraryStop } from '@/modules/plans/types';
import type { UserBrief, TripStatus, IsoDateTime } from '@/shared/types/domain';

/** Per-user tracking settings (UC-08-0002). Location never leaves the device. */
export type TrackingSettings = {
  gps: boolean;
  /** Offer alternatives when off schedule (UC-08-0001 4.1). */
  hints: boolean;
  radiusM: 50 | 100 | 300;
  remindMinutes: 10 | 15 | 30;
};

/** The server's defaults: saving them is how a person goes back to them. */
export const DEFAULT_TRACKING: TrackingSettings = {
  gps: false,
  hints: true,
  radiusM: 100,
  remindMinutes: 15,
};

export type AdjustmentReason =
  'late' | 'other' | 'tired' | 'closed' | 'weather';

/** Three states only; there is no "rejected" (UC-08-0004). */
export type AdjustmentStatus = 'pending' | 'applied' | 'expired';

export type AdjustmentChange = {
  text: string;
  kind: 'add' | 'move' | 'remove' | 'replace' | 'warning';
};

export type Adjustment = {
  id: string;
  date: string;
  /** "Từ 09:00 hôm nay, 4 điểm còn lại". */
  scope: string;
  /** False while the hội thoại has not got the message. */
  posted?: boolean;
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

/** What Gin works out again when an alternative is sent. */
export type AdjustmentChoice = {
  day: number;
  seq: number;
  planId: string;
  placeId?: string;
  revision: string;
  kind: 'drop' | 'later' | 'refit' | 'replace';
};

/** A checked alternative for the remaining part, private to the sender (UC-08-0003 step 5). */
export type Alternative = {
  id: string;
  title: string;
  delta: string;
  detail: string;
  imageUrl: null | string;
  /** The whole day after the change, from Gin only. */
  stops?: ItineraryStop[];
  choice?: AdjustmentChoice;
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
  status: TripStatus;
  /** Index of today in `days`, or -1 when no day of the plan is today. */
  todayIndex: number;
  days: ItineraryDay[];
  adjustments: Adjustment[];
  settings: TrackingSettings;
};
