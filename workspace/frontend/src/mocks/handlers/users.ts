import type { Contact } from '@/modules/trips/types';
import type { BankAccount } from '@/modules/profile/types';
import type { ProfileInfoInput } from '@/modules/profile/types';
import type { TravelPreferences } from '@/modules/preferences/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';
import { EMPTY_PREFERENCES } from '@/modules/preferences/constants';

import { ok, api, body, fail, session, unauthorized } from '../http';
import { db, BANKS, persist, toBrief, findUser, publicUser } from '../db';

const me = () => findUser(session.userId());

const USERNAME_RE = /^[a-z0-9._]{3,30}$/;

export const userHandlers = [
  http.get(api(ENDPOINTS.USERS.ME), async () => {
    const user = me();
    return user ? ok(publicUser(user)) : unauthorized();
  }),

  http.patch(api(ENDPOINTS.USERS.ME), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const input = await body<ProfileInfoInput>(request);
    const username = input.username?.trim().toLowerCase();
    if (username !== undefined && username !== user.username) {
      if (!USERNAME_RE.test(username)) {
        return fail(400, 'Tên tài khoản chưa đúng quy tắc.', 'VALIDATION', {
          username: [
            'Chỉ gồm chữ thường không dấu, số, dấu chấm hoặc gạch dưới, dài 3–30 ký tự',
          ],
        });
      }
      if (db.users.some(u => u.id !== user.id && u.username === username)) {
        return fail(409, 'Tên tài khoản đã có người dùng.', 'USERNAME_TAKEN', {
          username: ['Tên tài khoản này đã có người dùng. Hãy chọn tên khác'],
        });
      }
      user.username = username;
    }
    user.fullName = input.fullName;
    user.phone = input.phone || null;
    persist();
    return ok(publicUser(user));
  }),

  http.post(api(ENDPOINTS.USERS.TOUR_DONE), async () => {
    const user = me();
    if (!user) return unauthorized();
    user.tourCompleted = true;
    persist();
    return ok(publicUser(user));
  }),

  http.post(api(ENDPOINTS.USERS.TERMS_CONSENT), async () => {
    const user = me();
    if (!user) return unauthorized();
    user.termsAccepted = true;
    persist();
    return ok(publicUser(user));
  }),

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

  // UC-01-0008: the current password is required unless the account has none.
  http.put(api(ENDPOINTS.USERS.PASSWORD), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const { password, currentPassword } = await body<{
      password: string;
      currentPassword?: string;
    }>(request);
    if (user.hasPassword && currentPassword !== user.password) {
      return fail(400, 'Mật khẩu hiện tại không đúng.', 'WRONG_PASSWORD', {
        currentPassword: ['Mật khẩu hiện tại không đúng'],
      });
    }
    user.password = password;
    user.hasPassword = true;
    persist();
    return ok(publicUser(user));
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
