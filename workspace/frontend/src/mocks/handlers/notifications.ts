import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist } from '../db';
import { ok, api, fail, session, unauthorized } from '../http';

export const notificationHandlers = [
  // Newest first.
  http.get(api(ENDPOINTS.NOTIFICATIONS.LIST), async () => {
    const userId = session.userId();
    if (!userId) return unauthorized();
    const list = [...(db.notifications[userId] ?? [])].sort((a, b) =>
      b.createdAt.localeCompare(a.createdAt)
    );
    return ok(list);
  }),

  // The server marks it read, not the client.
  http.get(api(ENDPOINTS.NOTIFICATIONS.OPEN(':id')), async ({ params }) => {
    const userId = session.userId();
    if (!userId) return unauthorized();
    const item = db.notifications[userId]?.find(n => n.id === params.id);
    if (!item) return fail(404, 'Không tìm thấy thông báo.', 'NOT_FOUND');
    item.read = true;
    persist();
    return ok({ ...item, available: true });
  }),
];
