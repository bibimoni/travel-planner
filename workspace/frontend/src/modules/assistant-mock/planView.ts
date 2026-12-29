import type { PlanItem } from './types';

import { formatVnd } from '@/shared/lib/format';

/** Calendar date of day N (1-based) of a plan starting on `start`. */
export const planDate = (start: string, day: number) => {
  const date = new Date(`${start}T00:00:00`);
  date.setDate(date.getDate() + day - 1);
  return date;
};

const minutes = (from: string, to: string) =>
  Math.max(0, Math.round((Date.parse(to) - Date.parse(from)) / 60_000));

/** Minutes between leaving one stop and arriving at the next. */
export const legMinutes = (items: PlanItem[], index: number) =>
  index > 0 ? minutes(items[index - 1]!.departAt, items[index]!.arriveAt) : 0;

const CATEGORY_LABELS: Record<string, string> = {
  base: 'Chỗ ở',
  art: 'Nghệ thuật',
  culture: 'Văn hoá',
  history: 'Lịch sử',
  leisure: 'Vui chơi, giải trí',
};

export const categoryLabel = (category?: string) =>
  category && (CATEGORY_LABELS[category] ?? category);

/** Straight-line distance, the same measure the solver plans with. */
type Point = { lat: number; lon: number };

export const distanceMetres = (a: Point, b: Point) => {
  const rad = Math.PI / 180;
  const h =
    Math.sin(((b.lat - a.lat) * rad) / 2) ** 2 +
    Math.cos(a.lat * rad) *
      Math.cos(b.lat * rad) *
      Math.sin(((b.lon - a.lon) * rad) / 2) ** 2;
  return 12_742_000 * Math.asin(Math.sqrt(h));
};

export const distanceLabel = (a: Point, b: Point) => {
  const metres = distanceMetres(a, b);
  return metres < 1000
    ? `${Math.round(metres / 10) * 10} m`
    : `${(metres / 1000).toFixed(1).replace('.', ',')} km`;
};

export const durationLabel = (total: number) => {
  const hours = Math.floor(total / 60);
  const rest = total % 60;
  if (!hours) return `${rest} phút`;
  return rest ? `${hours} giờ ${rest} phút` : `${hours} giờ`;
};

/** The ticket of a stop for one person; an unknown one is not free. */
export const feeText = (item: Pick<PlanItem, 'estCostVnd' | 'feeUnknown'>) => {
  if (item.feeUnknown) return 'Chưa rõ giá vé';
  return item.estCostVnd ? formatVnd(item.estCostVnd) : 'Miễn phí';
};
