import type { Contact } from '@/modules/trips/types';
import type { BankAccount } from '@/modules/profile/types';
import type { TravelPreferences } from '@/modules/preferences/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';
import { EMPTY_PREFERENCES } from '@/modules/preferences/constants';

import { ok, api, body, fail, session, unauthorized } from '../http';
import { db, BANKS, persist, toBrief, findUser, publicUser } from '../db';

const me = () => findUser(session.userId());

export const userHandlers = [
  http.get(api(ENDPOINTS.USERS.PREFERENCES), async () => {
    const user = me();
    if (!user) return unauthorized();
    return ok(db.preferences[user.id] ?? EMPTY_PREFERENCES);
  }),

  http.put(api(ENDPOINTS.USERS.PREFERENCES), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const prefs = {
      ...(await body<TravelPreferences>(request)),
      updatedAt: new Date().toISOString(),
    };
    db.preferences[user.id] = prefs;
    user.onboarded = true;
    persist();
    return ok(prefs);
  }),

  // UC-01-0006. The real flow is a redirect through Google and Gin.
  http.put(api(ENDPOINTS.USERS.GOOGLE_LINK), async () => {
    const user = me();
    if (!user) return unauthorized();
    user.googleEmail = user.email;
    persist();
    return ok(publicUser(user));
  }),

  http.delete(api(ENDPOINTS.USERS.GOOGLE_LINK), async () => {
    const user = me();
    if (!user) return unauthorized();
    if (!user.hasPassword) {
      return fail(
        409,
        'Không thể hủy liên kết Google vì tài khoản chưa có mật khẩu, bạn sẽ không còn cách nào để đăng nhập. Hãy đặt mật khẩu trước.',
        'LAST_SIGN_IN_METHOD'
      );
    }
    user.googleEmail = null;
    persist();
    return ok(publicUser(user));
  }),

  http.get(api(ENDPOINTS.BANKS), async () => ok(BANKS)),

  http.get(api(ENDPOINTS.USERS.BANK), async () => {
    const user = me();
    if (!user) return unauthorized();
    return ok(db.bankAccounts[user.id] ?? null);
  }),

  http.put(api(ENDPOINTS.USERS.BANK), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const account = await body<BankAccount>(request);
    db.bankAccounts[user.id] = account;
    persist();
    return ok(account);
  }),

  // Friends the user can invite quickly (UC-04-0001 2.2). They still have to accept.
  http.get(api(ENDPOINTS.USERS.CONTACTS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const q = new URL(request.url).searchParams.get('q')?.toLowerCase() ?? '';
    const contacts: Contact[] = db.friendships
      .filter(([a, b]) => a === user.id || b === user.id)
      .map(([a, b]) => findUser(a === user.id ? b : a)!)
      .filter(
        u =>
          !q ||
          u.fullName.toLowerCase().includes(q) ||
          u.username.includes(q.replace(/^@/, '')) ||
          u.email.toLowerCase().startsWith(q)
      )
      .map(u => ({ ...toBrief(u), email: u.email }));
    return ok(contacts);
  }),
];
