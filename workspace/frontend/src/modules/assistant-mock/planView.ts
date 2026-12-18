import type { PlanItem } from './types';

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
