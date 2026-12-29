import { z } from 'zod';

const email = z
  .string()
  .trim()
  .min(1, 'Nhập email của bạn')
  .pipe(z.email({ error: 'Email chưa đúng định dạng' }));

export type PasswordRule = {
  id: string;
  label: string;
  /** Required rules block submit; the others only raise the strength. */
  required: boolean;
  test: (value: string) => boolean;
};

/**
 * Password rules shown in the "?" hint (PasswordHint) and enforced by
 * `newPassword` below. Keep both in sync by editing only this list.
 * The required ones are those of Gin (validPassword).
 */
export const PASSWORD_RULES: PasswordRule[] = [
  {
    id: 'length',
    required: true,
    label: 'Ít nhất 8 ký tự',
    test: v => v.length >= 8,
  },
  {
    id: 'upper',
    required: true,
    label: 'Có chữ hoa',
    test: v => /\p{Lu}/u.test(v),
  },
  {
    id: 'digit',
    required: true,
    label: 'Có chữ số',
    test: v => /[0-9]/.test(v),
  },
  {
    id: 'long',
    required: false,
    test: v => v.length >= 12,
    label: 'Từ 12 ký tự trở lên',
  },
  {
    id: 'case',
    required: false,
    label: 'Có cả chữ hoa và chữ thường',
    test: v => /[A-Z]/.test(v) && /[a-z]/.test(v),
  },
  {
    id: 'special',
    required: false,
    test: v => /[^A-Za-z0-9]/.test(v),
    label: 'Có ký tự đặc biệt, ví dụ ! @ # -',
  },
];

const RULE_ERRORS: Record<string, string> = {
  digit: 'Mật khẩu cần có chữ số',
  upper: 'Mật khẩu cần có chữ hoa',
  length: 'Mật khẩu cần ít nhất 8 ký tự',
};

export const newPassword = z.string().superRefine((value, ctx) => {
  // Report the first unmet required rule, in list order.
  const failed = PASSWORD_RULES.find(r => r.required && !r.test(value));
  if (failed) {
    ctx.addIssue({
      code: 'custom',
      message: RULE_ERRORS[failed.id] ?? failed.label,
    });
  }
});

export const loginSchema = z.object({
  email,
  remember: z.boolean(),
  password: z.string().min(1, 'Nhập mật khẩu'),
});

/** Sign-up step 1: only the email and the terms. */
export const registerSchema = z.object({
  email,
  acceptTerms: z.literal(true, {
    error: 'Bạn cần đồng ý với Điều khoản sử dụng và Chính sách quyền riêng tư',
  }),
});

const code = z
  .string()
  .trim()
  .regex(/^\d{6}$/, 'Nhập đủ 6 chữ số');

/** Sign-up step 2 and reset step 2: its own page, the code from the email. */
export const codeSchema = z.object({ code });

/** Sign-up step 3: the password, once the code was accepted. */
export const verifyRegistrationSchema = z
  .object({ password: newPassword, confirmPassword: z.string() })
  .refine(v => v.password === v.confirmPassword, {
    path: ['confirmPassword'],
    message: 'Mật khẩu nhập lại chưa khớp',
  });

export const forgotPasswordSchema = z.object({ email });

export const resetPasswordSchema = z
  .object({ password: newPassword, confirmPassword: z.string() })
  .refine(v => v.password === v.confirmPassword, {
    path: ['confirmPassword'],
    message: 'Mật khẩu nhập lại chưa khớp',
  });

/** 0–4, shown under the password field on the register screen. */
export const passwordStrength = (value: string) => {
  let score = 0;
  if (value.length >= 8) score++;
  if (value.length >= 12) score++;
  if (/[A-Z]/.test(value) && /[a-z]/.test(value)) score++;
  if (/[0-9]/.test(value) && /[^A-Za-z0-9]/.test(value)) score++;
  return score;
};

/** UC-01-0008: change (needs the current password) or set (Google-only account). */
export const changePasswordSchema = z
  .object({
    password: newPassword,
    confirmPassword: z.string(),
    currentPassword: z.string(),
  })
  .refine(v => v.password === v.confirmPassword, {
    path: ['confirmPassword'],
    message: 'Mật khẩu nhập lại chưa khớp',
  });
