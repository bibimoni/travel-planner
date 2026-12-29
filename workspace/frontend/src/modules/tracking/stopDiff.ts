import type { ItineraryStop } from '@/modules/plans/types';
import type { AdjustmentReason } from '@/modules/tracking/types';

export type StopChange = {
  /** Time after the change; for a dropped stop, the time it had. */
  time: string;
  name: string;
  /** Only when a kept stop moves: the time it had. */
  was?: string;
  /** Of the stop in the lịch trình now in force; absent on a new one. */
  stopId?: string;
  kind: 'add' | 'move' | 'remove';
};

export type StopDiff = { costDelta: number; changes: StopChange[] };

export const REASON_LABEL: Record<AdjustmentReason, string> = {
  weather: 'Trời mưa',
  other: 'Lý do khác',
  tired: 'Mệt, muốn nghỉ',
  late: 'Cả nhóm đang trễ',
  closed: 'Địa điểm đóng cửa',
};

/** The same place twice in a day stays two stops. */
const keyed = (stops: ItineraryStop[]) => {
  const seen = new Map<string, number>();
  return stops.map(stop => {
    const place = stop.placeId ?? stop.placeName;
    const n = seen.get(place) ?? 0;
    seen.set(place, n + 1);
    return [`${place}#${n}`, stop] as const;
  });
};

const cost = (stops: ItineraryStop[]) =>
  stops.reduce((sum, stop) => sum + (stop.cost ?? 0), 0);

/** What a proposal changes in one whole day of the lịch trình in force. */
export function diffStops(
  before: ItineraryStop[],
  after: ItineraryStop[]
): StopDiff {
  const old = new Map(keyed(before));
  const next = new Map(keyed(after));
  const changes: StopChange[] = [];
  for (const [key, stop] of old)
    if (!next.has(key))
      changes.push({
        kind: 'remove',
        stopId: stop.id,
        time: stop.time,
        name: stop.placeName,
      });
  for (const [key, stop] of next) {
    const was = old.get(key);
    if (!was)
      changes.push({ kind: 'add', time: stop.time, name: stop.placeName });
    else if (was.time !== stop.time)
      changes.push({
        kind: 'move',
        was: was.time,
        stopId: was.id,
        time: stop.time,
        name: stop.placeName,
      });
  }
  return { changes, costDelta: cost(after) - cost(before) };
}

/** "Trời mưa: đổi Phố đi bộ sang Bảo tàng Phụ nữ". */
export function proposalTitle(reason: AdjustmentReason, diff?: StopDiff) {
  const label = REASON_LABEL[reason];
  const of = (kind: StopChange['kind']) =>
    diff?.changes.filter(c => c.kind === kind) ?? [];
  const [dropped] = of('remove');
  const [added] = of('add');
  const moved = of('move');
  if (dropped && added)
    return `${label}: đổi ${dropped.name} sang ${added.name}`;
  if (dropped) return `${label}: bỏ ${dropped.name}`;
  if (moved.length === 1) return `${label}: dời giờ ${moved[0]!.name}`;
  if (moved.length) return `${label}: dời giờ ${moved.length} điểm`;
  return label;
}
