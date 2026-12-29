import type { CurrentUser } from '@/modules/auth/types';

/** A leader who did not write any of the fixtures' proposals. */
export const testUser: CurrentUser = {
  id: 'u-an',
  phone: null,
  adminRoles: [],
  username: 'an',
  avatarUrl: null,
  onboarded: true,
  hasPassword: true,
  googleEmail: null,
  termsAccepted: true,
  tourCompleted: true,
  fullName: 'Nguyễn An',
  email: 'an@example.com',
};

const dateOf = (dayNo: number) =>
  new Date(Date.UTC(2030, 4, 10 + dayNo - 1)).toISOString().slice(0, 10);

export type WireStop = {
  seq: number;
  lat: number;
  lon: number;
  phone?: string;
  place_id: string;
  arrive_at: string;
  depart_at: string;
  place_name: string;
  est_cost_vnd: number;
};

/** A stop as Gin sends it in snake_case; `dayNo` puts it on 2030-05-10 + dayNo - 1. */
export const wireStop = (
  dayNo: number,
  seq: number,
  placeId: string,
  placeName: string,
  phone?: string
): WireStop => ({
  seq,
  lat: 21.03,
  lon: 105.85,
  est_cost_vnd: 0,
  place_id: placeId,
  place_name: placeName,
  arrive_at: `${dateOf(dayNo)}T08:00:00+07:00`,
  depart_at: `${dateOf(dayNo)}T09:00:00+07:00`,
  ...(phone ? { phone } : {}),
});

export const wireDay = (n: number, items: WireStop[]) => ({
  items,
  day: n,
  date: dateOf(n),
});
