import type { z } from 'zod';
import type { UserBrief } from '@/shared/types/domain';
import type {
  loginSchema,
  registerSchema,
  resetPasswordSchema,
  forgotPasswordSchema,
  verifyRegistrationSchema,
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

/** Sign-up step 1: email + terms (UC-01-0001). `next` comes back as `returnTo`. */
export type RegisterInput = z.infer<typeof registerSchema> & {
  next?: null | string;
};

/** E-mail plus the 6-digit code, as checked on the code page. */
export type CodeCheckInput = { code: string; email: string };

/** Sign-up step 3: the code accepted on step 2 plus the new password. */
export type VerifyRegistrationInput = Omit<
  z.infer<typeof verifyRegistrationSchema>,
  'confirmPassword'
> &
  CodeCheckInput;

export type ForgotPasswordInput = z.infer<typeof forgotPasswordSchema>;

/** UC-01-0004: the code e-mailed by `forgot` plus the new password. */
export type ResetPasswordInput = Omit<
  z.infer<typeof resetPasswordSchema>,
  'confirmPassword'
> &
  CodeCheckInput;

/** Auth payload plus the profile, as the app uses it after sign-in. */
export type SignedIn = { returnTo?: string; user: CurrentUser };
