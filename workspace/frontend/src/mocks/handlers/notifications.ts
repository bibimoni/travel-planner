import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist } from '../db';
import { ok, api, session, unauthorized } from '../http';

export const notificationHandlers = [
  http.get(api(ENDPOINTS.NOTIFICATIONS.LIST), async () => {
    const userId = session.userId();
    if (!userId) return unauthorized();
    return ok(db.notifications[userId] ?? []);
  }),

  http.post(api(ENDPOINTS.NOTIFICATIONS.READ_ALL), async () => {
    const userId = session.userId();
    if (!userId) return unauthorized();
    (db.notifications[userId] ?? []).forEach(n => (n.read = true));
    persist();
    return ok(null);
  }),
];
