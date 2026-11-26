import type { UserSearchResult } from '@/modules/friends/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

const me = () => findUser(session.userId());

/** Lower case without accents, so "hoang" finds "Hoàng Anh". */
const fold = (v: string) =>
  v
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/đ/g, 'd')
    .toLowerCase();

const friendsOf = (userId: string) =>
  db.friendships
    .filter(([a, b]) => a === userId || b === userId)
    .map(([a, b, since]) => ({ since, otherId: a === userId ? b : a }));

/** Relation between two accounts. At most one exists per pair (FR-100). */
const relationBetween = (meId: string, otherId: string) => {
  if (meId === otherId) return { relation: 'self' as const };
  if (
    db.friendships.some(
      ([a, b]) => (a === meId && b === otherId) || (a === otherId && b === meId)
    )
  ) {
    return { relation: 'friend' as const };
  }
  const sent = db.friendRequests.find(
    r => r.fromId === meId && r.toId === otherId
  );
  if (sent) return { requestId: sent.id, relation: 'request_sent' as const };
  const received = db.friendRequests.find(
    r => r.fromId === otherId && r.toId === meId
  );
  if (received)
    return { requestId: received.id, relation: 'request_received' as const };
  return { relation: 'none' as const };
};

export const friendHandlers = [
  // UC-02-0007: friends with the time they became friends, newest first.
  http.get(api(ENDPOINTS.FRIENDS.LIST), async () => {
    const user = me();
    if (!user) return unauthorized();
    const list = friendsOf(user.id)
      .map(f => ({ since: f.since, user: toBrief(findUser(f.otherId)!) }))
      .sort((a, b) => b.since.localeCompare(a.since));
    return ok(list);
  }),

  http.get(api(ENDPOINTS.FRIENDS.REQUESTS), async () => {
    const user = me();
    if (!user) return unauthorized();
    const view = (fromTo: 'toId' | 'fromId', other: 'toId' | 'fromId') =>
      db.friendRequests
        .filter(r => r[fromTo] === user.id)
        .map(r => ({
          id: r.id,
          createdAt: r.createdAt,
          user: toBrief(findUser(r[other])!),
        }))
        .sort((a, b) => b.createdAt.localeCompare(a.createdAt));
    return ok({
      sent: view('fromId', 'toId'),
      received: view('toId', 'fromId'),
    });
  }),

  // UC-02-0004: search by email, tên tài khoản or name; results show name, @username and avatar.
  http.get(api(ENDPOINTS.FRIENDS.SEARCH), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const q = (new URL(request.url).searchParams.get('q') ?? '')
      .trim()
      .toLowerCase();
    if (q.length < 2) return ok([] as UserSearchResult[]);
    const results: UserSearchResult[] = db.users
      .filter(
        u =>
          fold(u.fullName).includes(fold(q)) ||
          u.username.startsWith(q.replace(/^@/, '')) ||
          u.email.toLowerCase().startsWith(q)
      )
      .slice(0, 8)
      .map(u => {
        const rel = relationBetween(user.id, u.id);
        const [name, domain] = u.email.split('@');
        const email =
          rel.relation === 'friend' || q === u.email.toLowerCase()
            ? u.email
            : `${name!.slice(0, 2)}•••@${domain}`;
        return { email, user: toBrief(u), ...rel };
      });
    return ok(results);
  }),

  http.post(api(ENDPOINTS.FRIENDS.REQUESTS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const { userId } = await body<{ userId: string }>(request);
    if (userId === user.id)
      return fail(400, 'Bạn không thể kết bạn với chính mình.', 'SELF');
    const target = findUser(userId);
    if (!target) return fail(404, 'Không tìm thấy tài khoản.', 'NOT_FOUND');
    const rel = relationBetween(user.id, userId);
    if (rel.relation === 'friend')
      return fail(409, 'Hai bạn đã là bạn bè.', 'ALREADY_FRIENDS');
    if (rel.relation === 'request_sent') {
      return fail(
        409,
        'Bạn đã gửi lời mời kết bạn cho người này và đang chờ trả lời.',
        'REQUEST_PENDING'
      );
    }
    // 4.1: they already asked us, so go and answer theirs instead of creating a second one.
    if (rel.relation === 'request_received') {
      return fail(
        409,
        'Người này đã gửi lời mời kết bạn cho bạn. Hãy trả lời lời mời đó.',
        'REQUEST_RECEIVED'
      );
    }
    const req = {
      id: id('fr'),
      toId: userId,
      fromId: user.id,
      createdAt: new Date().toISOString(),
    };
    db.friendRequests.push(req);
    (db.notifications[userId] ??= []).unshift({
      id: id('n'),
      read: false,
      link: '/friends',
      kind: 'invitation',
      actor: toBrief(user),
      createdAt: req.createdAt,
      text: `**${user.fullName}** gửi lời mời kết bạn`,
    });
    persist();
    return ok({ id: req.id });
  }),

  // UC-02-0005: only the recipient accepts; the sender is notified.
  http.post(api(ENDPOINTS.FRIENDS.ACCEPT(':id')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const req = db.friendRequests.find(
      r => r.id === params.id && r.toId === user.id
    );
    if (!req)
      return fail(
        410,
        'Lời mời không còn hiệu lực (người gửi đã thu hồi).',
        'REQUEST_GONE'
      );
    db.friendRequests = db.friendRequests.filter(r => r.id !== req.id);
    db.friendships.push([req.fromId, req.toId, new Date().toISOString()]);
    (db.notifications[req.fromId] ??= []).unshift({
      id: id('n'),
      read: false,
      link: '/friends',
      kind: 'invitation',
      actor: toBrief(user),
      createdAt: new Date().toISOString(),
      text: `**${user.fullName}** đã chấp nhận lời mời kết bạn`,
    });
    persist();
    return ok(null);
  }),

  // Decline (recipient, silent: the sender is not told) or withdraw (sender).
  http.delete(api(ENDPOINTS.FRIENDS.CANCEL(':id')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const req = db.friendRequests.find(
      r => r.id === params.id && (r.toId === user.id || r.fromId === user.id)
    );
    if (!req) return fail(410, 'Lời mời không còn hiệu lực.', 'REQUEST_GONE');
    db.friendRequests = db.friendRequests.filter(r => r.id !== req.id);
    persist();
    return ok(null);
  }),

  // UC-02-0006: either side can unfriend; the other is not told.
  http.delete(api(ENDPOINTS.FRIENDS.REMOVE(':userId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    db.friendships = db.friendships.filter(
      ([a, b]) =>
        !(
          (a === user.id && b === params.userId) ||
          (a === params.userId && b === user.id)
        )
    );
    persist();
    return ok(null);
  }),
];
