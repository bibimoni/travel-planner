import { z } from 'zod';

const email = z
  .string()
  .trim()
  .min(1, 'Nhập email của bạn')
  .pipe(z.email({ error: 'Email chưa đúng định dạng' }));

const newPassword = z
  .string()
  .min(8, 'Mật khẩu cần ít nhất 8 ký tự')
  .regex(/[A-Za-z]/, 'Mật khẩu cần có chữ cái')
  .regex(/[0-9]/, 'Mật khẩu cần có chữ số');

export const loginSchema = z.object({
  email,
  remember: z.boolean(),
  password: z.string().min(1, 'Nhập mật khẩu'),
});

export const registerSchema = z.object({
  email,
  password: newPassword,
  fullName: z.string().trim().min(2, 'Nhập họ và tên').max(80),
  acceptTerms: z.literal(true, {
    error: 'Bạn cần đồng ý với Điều khoản sử dụng',
  }),
});

export const verifyEmailSchema = z.object({
  verificationId: z.string(),
  code: z.string().regex(/^\d{6}$/, 'Mã gồm 6 chữ số'),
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
