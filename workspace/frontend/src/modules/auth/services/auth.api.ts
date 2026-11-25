import type {
  LoginInput,
  CurrentUser,
  RegisterInput,
  RegisterResult,
  RegistrationToken,
  ResetPasswordInput,
  ForgotPasswordInput,
  CompleteRegistrationInput,
} from '@/modules/auth/types';

import { api, API_URL } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const authApi = {
  logout: () => api.post<null>(ENDPOINTS.AUTH.LOGOUT),
  completeTour: () => api.post<CurrentUser>(ENDPOINTS.USERS.TOUR_DONE),
  acceptTerms: () => api.post<CurrentUser>(ENDPOINTS.USERS.TERMS_CONSENT),
  /** Mock mode only; Gin handles Google with a browser redirect. */
  googleMock: () => api.post<CurrentUser>(`${ENDPOINTS.AUTH.GOOGLE}/mock`),
  me: () =>
    api.get<CurrentUser>(ENDPOINTS.USERS.ME, { skipAuthRedirect: true }),
  login: (input: LoginInput) =>
    api.post<CurrentUser>(ENDPOINTS.AUTH.LOGIN, input),
  register: (input: RegisterInput) =>
    api.post<RegisterResult>(ENDPOINTS.AUTH.REGISTER, input),
  forgotPassword: (input: ForgotPasswordInput) =>
    api.post<null>(ENDPOINTS.AUTH.FORGOT_PASSWORD, input),
  /** Full-page navigation target for "Tiếp tục với Google". */
  googleUrl: (next?: string) =>
    `${API_URL}${ENDPOINTS.AUTH.GOOGLE}${next ? `?next=${encodeURIComponent(next)}` : ''}`,
  completeRegistration: (input: CompleteRegistrationInput) =>
    api.post<CurrentUser>(ENDPOINTS.AUTH.REGISTER_COMPLETE, input),
  resetPassword: ({ token, password }: ResetPasswordInput) =>
    api.post<null>(ENDPOINTS.AUTH.RESET_PASSWORD, { token, password }),
  resendRegistration: (email: string) =>
    api.post<{ resendAfter: number }>(ENDPOINTS.AUTH.REGISTER_RESEND, {
      email,
    }),
  /** Resolve the emailed link; 410 when it expired or was already used. */
  registrationToken: (token: string) =>
    api.get<RegistrationToken>(ENDPOINTS.AUTH.REGISTER_TOKEN(token), {
      skipAuthRedirect: true,
    }),
};
