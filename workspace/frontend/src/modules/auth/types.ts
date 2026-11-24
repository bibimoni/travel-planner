import type { z } from 'zod';
import type { UserBrief } from '@/shared/types/domain';
import type {
  loginSchema,
  registerSchema,
  verifyEmailSchema,
  resetPasswordSchema,
  forgotPasswordSchema,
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
  adminRoles: AdminRole[];
  googleEmail?: null | string;
};

export type LoginInput = z.infer<typeof loginSchema>;
export type RegisterInput = z.infer<typeof registerSchema>;
export type VerifyEmailInput = z.infer<typeof verifyEmailSchema>;
export type ForgotPasswordInput = z.infer<typeof forgotPasswordSchema>;
export type ResetPasswordInput = z.infer<typeof resetPasswordSchema> & {
  token: string;
};

export type RegisterResult = {
  /** Seconds the code stays valid. */
  expiresIn: number;
  maskedEmail: string;
  /** Seconds until "Gửi lại" is allowed. */
  resendAfter: number;
  verificationId: string;
};
