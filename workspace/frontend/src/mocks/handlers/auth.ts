import type {
  LoginInput,
  RegisterInput,
  VerifyEmailInput,
  ResetPasswordInput,
} from '@/modules/auth/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, findUser, publicUser, type MockUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

/** The OTP the mock accepts (shown on the screen in mock mode). */
export const MOCK_OTP = '482017';

type PendingRegistration = RegisterInput & { verificationId: string };
const pending = new Map<string, PendingRegistration>();

const mask = (email: string) => {
  const [name, domain] = email.split('@');
  return `${name!.slice(0, 2)}***@${domain}`;
};

export const authHandlers = [
  http.post(api(ENDPOINTS.AUTH.LOGIN), async ({ request }) => {
    const input = await body<LoginInput>(request);
    const user = db.users.find(
      u => u.email.toLowerCase() === input.email?.toLowerCase()
    );
    if (!user || !user.password || user.password !== input.password) {
      return fail(
        401,
        'Email hoặc mật khẩu không đúng.',
        'INVALID_CREDENTIALS'
      );
    }
    session.set(user.id, input.remember);
    return ok(publicUser(user));
  }),

  // Mock only: Gin runs the real OAuth redirect at GET /auth/google.
  http.post(api(`${ENDPOINTS.AUTH.GOOGLE}/mock`), async () => {
    const user = findUser('u-khanh')!;
    session.set(user.id);
    return ok(publicUser(user));
  }),

  http.post(api(ENDPOINTS.AUTH.LOGOUT), async () => {
    session.clear();
    return ok(null);
  }),

  http.post(api(ENDPOINTS.AUTH.REFRESH), async () =>
    session.userId() ? ok(null) : unauthorized()
  ),

  http.post(api(ENDPOINTS.AUTH.REGISTER), async ({ request }) => {
    const input = await body<RegisterInput>(request);
    const existing = db.users.find(u => u.email === input.email);
    if (existing?.password) {
      return fail(409, 'Email này đã có tài khoản.', 'EMAIL_TAKEN', {
        email: ['Email này đã có tài khoản. Đăng nhập hoặc đặt lại mật khẩu.'],
      });
    }
    const verificationId = id('ver');
    pending.set(verificationId, { ...input, verificationId });
    return ok({
      verificationId,
      expiresIn: 600,
      resendAfter: 45,
      maskedEmail: mask(input.email),
    });
  }),

  http.post(api(ENDPOINTS.AUTH.RESEND_CODE), async () =>
    ok({ resendAfter: 45 })
  ),

  http.post(api(ENDPOINTS.AUTH.VERIFY_EMAIL), async ({ request }) => {
    const input = await body<VerifyEmailInput>(request);
    const reg = pending.get(input.verificationId);
    if (!reg) {
      return fail(
        410,
        'Mã đã hết hạn. Đăng ký lại nhé.',
        'VERIFICATION_EXPIRED'
      );
    }
    if (input.code !== MOCK_OTP) {
      return fail(400, 'Mã xác minh không đúng.', 'INVALID_CODE', {
        code: ['Mã xác minh không đúng. Kiểm tra lại email.'],
      });
    }
    pending.delete(input.verificationId);

    // An existing Google-only account gets the password attached (CONTEXT.md).
    let user = db.users.find(u => u.email === reg.email);
    if (user) {
      user.password = reg.password;
      user.hasPassword = true;
    } else {
      user = {
        phone: null,
        id: id('u'),
        adminRoles: [],
        avatarUrl: null,
        onboarded: false,
        email: reg.email,
        hasPassword: true,
        googleEmail: null,
        tourCompleted: false,
        password: reg.password,
        fullName: reg.fullName,
      } satisfies MockUser;
      db.users.push(user);
      db.membership[user.id] = [];
    }
    persist();
    session.set(user.id);
    return ok(publicUser(user));
  }),

  http.post(api(ENDPOINTS.AUTH.FORGOT_PASSWORD), async () => ok(null)),

  http.post(api(ENDPOINTS.AUTH.RESET_PASSWORD), async ({ request }) => {
    const input = await body<ResetPasswordInput>(request);
    // The mock token is the user's email.
    const user =
      db.users.find(u => u.email === input.token) ?? findUser('u-khanh');
    if (user) {
      user.password = input.password;
      user.hasPassword = true;
      persist();
    }
    return ok(null);
  }),
];
