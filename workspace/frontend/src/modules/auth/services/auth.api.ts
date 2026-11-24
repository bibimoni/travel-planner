import type {
  LoginInput,
  CurrentUser,
  RegisterInput,
  RegisterResult,
  VerifyEmailInput,
  ResetPasswordInput,
  ForgotPasswordInput,
} from '@/modules/auth/types';

import { api, API_URL } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const authApi = {
  logout: () => api.post<null>(ENDPOINTS.AUTH.LOGOUT),
  completeTour: () => api.post<CurrentUser>(ENDPOINTS.USERS.TOUR_DONE),
  /** Mock mode only; Gin handles Google with a browser redirect. */
  googleMock: () => api.post<CurrentUser>(`${ENDPOINTS.AUTH.GOOGLE}/mock`),
  me: () =>
    api.get<CurrentUser>(ENDPOINTS.USERS.ME, { skipAuthRedirect: true }),
  login: (input: LoginInput) =>
    api.post<CurrentUser>(ENDPOINTS.AUTH.LOGIN, input),
  register: (input: RegisterInput) =>
    api.post<RegisterResult>(ENDPOINTS.AUTH.REGISTER, input),
  verifyEmail: (input: VerifyEmailInput) =>
    api.post<CurrentUser>(ENDPOINTS.AUTH.VERIFY_EMAIL, input),
  forgotPassword: (input: ForgotPasswordInput) =>
    api.post<null>(ENDPOINTS.AUTH.FORGOT_PASSWORD, input),
  /** Full-page navigation target for "Tiếp tục với Google". */
  googleUrl: (next?: string) =>
    `${API_URL}${ENDPOINTS.AUTH.GOOGLE}${next ? `?next=${encodeURIComponent(next)}` : ''}`,
  resetPassword: ({ token, password }: ResetPasswordInput) =>
    api.post<null>(ENDPOINTS.AUTH.RESET_PASSWORD, { token, password }),
  resendCode: (verificationId: string) =>
    api.post<{ resendAfter: number }>(ENDPOINTS.AUTH.RESEND_CODE, {
      verificationId,
    }),
};
