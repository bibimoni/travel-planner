import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, toBrief, findUser } from '../db';
import { ok, api, fail, session, unauthorized } from '../http';

const me = () => findUser(session.userId());

const MAX_MEMBERS = 12;

/** Null when the trip is full (UC-04-0003: reject at the member cap). */
const join = (userId: string, tripId: string) => {
  const user = findUser(userId)!;
  const trip =
    db.trips.find(t => t.id === tripId) ??
    db.pendingTrips.find(t => t.id === tripId);
  if (!trip) return null;
  if (!db.trips.includes(trip)) db.trips.unshift(trip);
  if (!db.membership[userId]?.includes(tripId)) {
    if ((db.members[tripId]?.length ?? 0) >= MAX_MEMBERS) return null;
    db.membership[userId] = [tripId, ...(db.membership[userId] ?? [])];
    trip.members = [...trip.members, toBrief(user)];
    (db.members[tripId] ??= []).push({
      role: 'member',
      user: toBrief(user),
      declaration: 'none',
      joinedAt: new Date().toISOString(),
    });
  }
  return trip;
};

export const invitationHandlers = [
  http.get(api(ENDPOINTS.INVITATIONS.MINE), async () => {
    const user = me();
    if (!user) return unauthorized();

    const list = db.invitations
      .filter(i => i.inviteeId === user.id)
      .map(i => ({ ...i, inviteeId: undefined }));
    return ok(list);
  }),

  http.post(api(ENDPOINTS.INVITATIONS.ACCEPT(':id')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const invitation = db.invitations.find(i => i.id === params.id);
    if (!invitation)
      return fail(404, 'Lời mời không còn hiệu lực.', 'INVITATION_NOT_FOUND');
    const trip = join(user.id, invitation.trip.id);
    if (!trip) {
      return fail(
        409,
        'Nhóm đã đạt số thành viên tối đa nên chưa thể tham gia.',
        'MEMBER_LIMIT'
      );
    }
    db.invitations = db.invitations.filter(i => i.id !== params.id);
    persist();
    return ok(trip);
  }),

  http.post(api(ENDPOINTS.INVITATIONS.DECLINE(':id')), async ({ params }) => {
    db.invitations = db.invitations.filter(i => i.id !== params.id);
    persist();
    return ok(null);
  }),

  http.get(api(ENDPOINTS.INVITATIONS.LINK(':code')), async ({ params }) => {
    const preview = db.inviteLinks[(params.code as string).toUpperCase()];
    return preview
      ? ok(preview)
      : fail(
          404,
          'Liên kết mời không tồn tại hoặc đã bị thu hồi.',
          'INVITE_LINK_NOT_FOUND'
        );
  }),

  http.post(
    api(ENDPOINTS.INVITATIONS.JOIN_LINK(':code')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const preview = db.inviteLinks[(params.code as string).toUpperCase()];
      if (!preview || preview.expired) {
        return fail(410, 'Liên kết mời đã hết hạn.', 'INVITE_LINK_EXPIRED');
      }
      const trip = join(user.id, preview.trip.id);
      persist();
      return ok(trip);
    }
  ),
];
