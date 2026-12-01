import type {
  LoginInput,
  RegisterInput,
  RegistrationToken,
  ResetPasswordInput,
  CompleteRegistrationInput,
} from '@/modules/auth/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { emailFromMockToken } from '../registrationToken';
import { id, ok, api, body, fail, session, unauthorized } from '../http';
import {
  db,
  persist,
  findUser,
  publicUser,
  type MockUser,
  usernameFromEmail,
} from '../db';

const LINK_EXPIRED = () =>
  fail(
    410,
    'Liên kết đăng ký đã hết hạn hoặc đã được dùng. Hãy gửi lại liên kết mới.',
    'REGISTRATION_LINK_EXPIRED'
  );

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

  // Step 1. Always succeeds (does not reveal whether the email exists);
  // Gin emails a sign-up link, or a sign-in hint if the account has a password.
  http.post(api(ENDPOINTS.AUTH.REGISTER), async ({ request }) => {
    const input = await body<RegisterInput>(request);
    if (!input.acceptTerms) {
      return fail(400, 'Bạn cần đồng ý với điều khoản.', 'VALIDATION', {
        acceptTerms: ['Bạn cần đồng ý với Điều khoản sử dụng'],
      });
    }
    return ok({
      expiresIn: 1800,
      resendAfter: 45,
      maskedEmail: mask(input.email),
    });
  }),

  http.post(api(ENDPOINTS.AUTH.REGISTER_RESEND), async () =>
    ok({ resendAfter: 45 })
  ),

  // Step 3a. Opening the link.
  http.get(api(ENDPOINTS.AUTH.REGISTER_TOKEN(':token')), async ({ params }) => {
    const email = emailFromMockToken(params.token as string);
    if (!email) return LINK_EXPIRED();
    const existing = db.users.find(u => u.email === email);
    if (existing?.password) {
      return fail(
        409,
        'Email này đã có tài khoản. Hãy đăng nhập hoặc đặt lại mật khẩu.',
        'EMAIL_TAKEN'
      );
    }
    const result: RegistrationToken = {
      email,
      hasGoogleAccount: !!existing,
      fullName: existing?.fullName ?? null,
    };
    return ok(result);
  }),

  // Step 3b. Set the password: create the account (or attach the password
  // to an existing Google-only account) and sign in.
  http.post(api(ENDPOINTS.AUTH.REGISTER_COMPLETE), async ({ request }) => {
    const input = await body<CompleteRegistrationInput>(request);
    const email = emailFromMockToken(input.token);
    if (!email) return LINK_EXPIRED();

    let user = db.users.find(u => u.email === email);
    if (user?.password) return LINK_EXPIRED();
    if (user) {
      user.password = input.password;
      user.hasPassword = true;
    } else {
      user = {
        email,
        phone: null,
        id: id('u'),
        adminRoles: [],
        avatarUrl: null,
        onboarded: false,
        hasPassword: true,
        googleEmail: null,
        termsAccepted: true,
        tourCompleted: false,
        password: input.password,
        fullName: input.fullName,
        username: usernameFromEmail(
          email,
          db.users.map(u => u.username)
        ),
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
    if (input.token === 'expired') {
      return fail(
        410,
        'Liên kết đặt lại mật khẩu không còn hiệu lực. Hãy yêu cầu liên kết mới.',
        'RESET_LINK_EXPIRED'
      );
    }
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
