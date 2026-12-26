import type {
  SignedIn,
  LoginInput,
  CurrentUser,
  RegisterInput,
  CodeCheckInput,
  ResetPasswordInput,
  ForgotPasswordInput,
  VerifyRegistrationInput,
} from '@/modules/auth/types';

import { ENDPOINTS } from '@/shared/constants/endpoints';
import { readFlags } from '@/modules/auth/lib/localFlags';
import { clearSession, getAccessToken } from '@/shared/lib/session';
import {
  api,
  startSession,
  refreshSession,
  type AuthPayload,
} from '@/shared/lib/api';

/** `GET /me` on Gin. */
export type Profile = {
  id: string;
  email: string;
  displayName: string;
  phone: null | string;
  avatarUrl: null | string;
};

/** Fields Gin does not have yet get defaults (see localFlags). */
export const toCurrentUser = (profile: Profile): CurrentUser => ({
  id: profile.id,
  adminRoles: [],
  hasPassword: true,
  googleEmail: null,
  termsAccepted: true,
  email: profile.email,
  phone: profile.phone,
  avatarUrl: profile.avatarUrl,
  fullName: profile.displayName,
  username: profile.email.split('@')[0]!.toLowerCase(),
  ...readFlags(profile.id),
});

const fetchMe = async () =>
  toCurrentUser(
    await api.get<Profile>(ENDPOINTS.USERS.ME, { skipAuthRedirect: true })
  );

/** Asked on every submit: Gin rejects register/login with an older version. */
const currentTermsVersion = async () =>
  (await api.get<{ version: string }>(ENDPOINTS.TERMS_CURRENT)).version;

const signIn = async (payload: AuthPayload): Promise<SignedIn> => {
  startSession(payload);
  return { user: await fetchMe(), returnTo: payload.returnTo };
};

export const authApi = {
  /** The refresh cookie restores the session after a reload. */
  me: async () => {
    if (!getAccessToken()) await refreshSession();
    return fetchMe();
  },
  forgotPassword: (input: ForgotPasswordInput) =>
    api.post<null>(ENDPOINTS.AUTH.FORGOT_PASSWORD, input),
  checkResetCode: ({ code, email }: CodeCheckInput) =>
    api.post<null>(ENDPOINTS.AUTH.RESET_CODE, { code, email }),
  checkRegistrationCode: ({ code, email }: CodeCheckInput) =>
    api.post<null>(ENDPOINTS.AUTH.REGISTER_CODE, { code, email }),
  resetPassword: ({ code, email, password }: ResetPasswordInput) =>
    api.post<null>(ENDPOINTS.AUTH.RESET_PASSWORD, {
      code,
      email,
      password,
      passwordConfirmation: password,
    }),
  /** Step 1; calling it again for the same email replaces the code (resend). */
  register: async ({ next, email }: RegisterInput) =>
    api.post<null>(ENDPOINTS.AUTH.REGISTER, {
      email,
      acceptedTermsVersion: await currentTermsVersion(),
      ...(next ? { returnTo: next } : {}),
    }),
  logout: async () => {
    try {
      await api.post<null>(ENDPOINTS.AUTH.LOGOUT);
    } finally {
      clearSession();
      const { logoutMatrixClient } = await import('@/shared/lib/matrix');
      await logoutMatrixClient().catch(() => undefined);
    }
  },
  /** Step 2: the code proves the email; the password is set only now. */
  verifyRegistration: async ({
    code,
    email,
    password,
  }: VerifyRegistrationInput) =>
    signIn(
      await api.post<AuthPayload>(ENDPOINTS.AUTH.REGISTER_VERIFY, {
        code,
        email,
        password,
        passwordConfirmation: password,
      })
    ),
  login: async ({ email, password }: LoginInput, next?: null | string) =>
    signIn(
      await api.post<AuthPayload>(ENDPOINTS.AUTH.LOGIN, {
        email,
        password,
        acceptedTermsVersion: await currentTermsVersion(),
        ...(next ? { returnTo: next } : {}),
      })
    ),
};
