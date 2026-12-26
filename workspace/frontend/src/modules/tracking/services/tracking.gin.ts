import type { PlanItem } from '@/modules/assistant-mock/types';
import type {
  LiveTrip,
  Adjustment,
  AdjustmentChoice,
  TrackingSettings,
  AlternativesResult,
} from '@/modules/tracking/types';

import { formatVnd, formatWeekdayDate } from '@/shared/lib/format';
import { toStop, clockOf } from '@/modules/plans/services/plans.gin';
import { toUser, type WirePerson } from '@/modules/trips/services/invites.gin';

type WireStop = Omit<PlanItem, 'day'> & { phone?: string };
type WireChange = {
  text: string;
  kind: keyof typeof CHANGE;
};

export type WireAdjustment = Pick<
  Adjustment,
  'id' | 'date' | 'note' | 'posted' | 'reason' | 'status' | 'createdAt'
> & {
  day: number;
  stops: WireStop[];
  author: WirePerson;
  appliedAt?: string;
  changes: WireChange[];
  appliedBy?: WirePerson;
};

export type WireLive = {
  title: string;
  planId: string;
  today: null | number;
  settings: TrackingSettings;
  adjustments: WireAdjustment[];
  status: 'ended' | 'in_progress' | 'not_started';
  days: { day: number; date: string; items: WireStop[] }[];
};

export type WireAlternatives = {
  planId: string;
  conflicts?: string[];
  alternatives: (Omit<AdjustmentChoice, 'planId'> & {
    summary: string;
    stops: WireStop[];
    costDeltaVnd: number;
    changes: WireChange[];
  })[];
};

const CHANGE = {
  later: 'move',
  drop: 'remove',
  replan: 'replace',
  travel: 'replace',
  replace: 'replace',
  warning: 'warning',
} as const;

const toChanges = (changes: WireChange[]) =>
  changes.map(({ kind, text }) => ({ text, kind: CHANGE[kind] }));

export const toAdjustment = (wire: WireAdjustment): Adjustment => ({
  ...wire,
  author: toUser(wire.author),
  changes: toChanges(wire.changes),
  appliedBy: wire.appliedBy && toUser(wire.appliedBy),
  stops: wire.stops.map(item => toStop(item, wire.day)),
  scope: `Ngày ${wire.day} · ${formatWeekdayDate(wire.date)}`,
});

export const toLive = (wire: WireLive, arrived: string[]): LiveTrip => ({
  arrived,
  planLabel: '',
  planId: wire.planId,
  planTitle: wire.title,
  settings: wire.settings,
  todayIndex: (wire.today ?? 0) - 1,
  adjustments: wire.adjustments.map(toAdjustment),
  status: wire.status === 'in_progress' ? 'ongoing' : wire.status,
  days: wire.days.map(({ day, date, items }) => ({
    date,
    stops: items.map(item => toStop(item, day)),
  })),
});

const costDelta = (vnd: number) =>
  vnd ? `${vnd > 0 ? '+' : ''}${formatVnd(vnd)}` : 'Không đổi chi phí';

export const toAlternatives = (wire: WireAlternatives): AlternativesResult => ({
  scope: '',
  explanation:
    wire.conflicts &&
    `Không có phương án nào phù hợp: ${wire.conflicts.join('; ')}.`,
  items: wire.alternatives.map(
    ({ day, seq, kind, placeId, revision, ...rest }) => ({
      imageUrl: null,
      title: rest.summary,
      id: `${kind}:${placeId ?? ''}`,
      changes: toChanges(rest.changes),
      delta: costDelta(rest.costDeltaVnd),
      stops: rest.stops.map(stop => toStop(stop, day)),
      choice: { day, seq, kind, placeId, revision, planId: wire.planId },
      detail:
        // From the stop before the change: the rest of the day stays the same.
        rest.stops
          .slice(Math.max(0, seq - 2))
          .map(stop => `${clockOf(stop.arriveAt)} ${stop.placeName}`)
          .join(' → ') || 'Ngày này không còn điểm nào',
    })
  ),
});

/** "Tôi đã đến" never leaves the device (UC-08-0001), so it lives in this browser. */
const arrivedKey = (userId: string, tripId: string) =>
  `ht_arrived:${userId}:${tripId}`;

export const readArrived = (userId: string, tripId: string): string[] => {
  try {
    return JSON.parse(localStorage.getItem(arrivedKey(userId, tripId)) ?? '[]');
  } catch {
    return [];
  }
};

export const markArrived = (userId: string, tripId: string, stopId: string) =>
  localStorage.setItem(
    arrivedKey(userId, tripId),
    JSON.stringify([...new Set([...readArrived(userId, tripId), stopId])])
  );
