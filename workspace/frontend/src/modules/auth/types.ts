import type { z } from 'zod';
import type { UserBrief } from '@/shared/types/domain';
import type {
  loginSchema,
  registerSchema,
  resetPasswordSchema,
  forgotPasswordSchema,
  completeRegistrationSchema,
} from './validators/authSchemas';

export type AdminRole = 'super_admin' | 'system_admin' | 'content_admin';

export type CurrentUser = UserBrief & {
  email: string;
  /** True once the first-time preference questions were saved or skipped. */
  onboarded: boolean;
  /** False for Google-only accounts. */
  hasPassword: boolean;
  phone?: null | string;
  tourCompleted: boolean;
  /**
   * False when the terms version the account agreed to is older than the
   * current one (UC-01-0002 2.1): the app asks to agree again before use.
   */
  termsAccepted: boolean;
  adminRoles: AdminRole[];
  googleEmail?: null | string;
};

export type LoginInput = z.infer<typeof loginSchema>;
/** Sign-up step 1. `next` is carried in the emailed link. */
export type RegisterInput = z.infer<typeof registerSchema> & {
  next?: null | string;
};

export type RegisterResult = {
  /** Seconds the link stays valid. */
  expiresIn: number;
  /** Masked address shown on the "check your inbox" screen. */
  maskedEmail: string;
  /** Seconds until "Gửi lại" is allowed. */
  resendAfter: number;
};

/** What the emailed link's token resolves to (sign-up step 3). */
export type RegistrationToken = {
  email: string;
  /** Name from the Google account, to pre-fill. */
  fullName?: null | string;
  /**
   * The email already has a Google-only account: the password is attached
   * to that account instead of creating a new one (CONTEXT.md).
   */
  hasGoogleAccount: boolean;
};

export type CompleteRegistrationInput = Omit<
  z.infer<typeof completeRegistrationSchema>,
  'confirmPassword'
> & { token: string };

export type ForgotPasswordInput = z.infer<typeof forgotPasswordSchema>;
export type ResetPasswordInput = z.infer<typeof resetPasswordSchema> & {
  token: string;
};
