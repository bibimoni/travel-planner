import type { Contact } from '@/modules/trips/types';
import type { BankAccount } from '@/modules/profile/types';
import type { ProfileInfoInput } from '@/modules/profile/types';
import type { TravelPreferences } from '@/modules/preferences/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';
import { EMPTY_PREFERENCES } from '@/modules/preferences/constants';

import { ok, api, body, fail, session, unauthorized } from '../http';
import {
  db,
  BANKS,
  persist,
  toBrief,
  findUser,
  publicUser,
  CONTACT_EXTRA,
} from '../db';

const me = () => findUser(session.userId());

export const userHandlers = [
  http.get(api(ENDPOINTS.USERS.ME), async () => {
    const user = me();
    return user ? ok(publicUser(user)) : unauthorized();
  }),

  http.patch(api(ENDPOINTS.USERS.ME), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const input = await body<ProfileInfoInput>(request);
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

  http.get(api(ENDPOINTS.USERS.CONTACTS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const q = new URL(request.url).searchParams.get('q')?.toLowerCase() ?? '';
    const contacts: Contact[] = db.users
      .filter(u => u.id !== user.id)
      .filter(
        u =>
          !q ||
          u.fullName.toLowerCase().includes(q) ||
          u.email.toLowerCase().includes(q)
      )
      .map(u => ({
        ...toBrief(u),
        email: u.email,
        fromGroup: 'Hội bạn Bách Khoa',
        ...CONTACT_EXTRA[u.id],
      }));
    return ok(contacts);
  }),
];
