import { z } from 'zod';

export const profileInfoSchema = z.object({
  fullName: z.string().trim().min(2, 'Nhập họ và tên').max(80),
  phone: z
    .string()
    .trim()
    .regex(/^(\+?84|0)[\d ]{9,12}$/, 'Số điện thoại chưa đúng')
    .or(z.literal('')),
  // UC-02-0002: unique; lowercase without accents, digits, "." or "_", 3–30 chars.
  username: z
    .string()
    .trim()
    .toLowerCase()
    .min(3, 'Tên tài khoản dài ít nhất 3 ký tự')
    .max(30, 'Tên tài khoản dài tối đa 30 ký tự')
    .regex(
      /^[a-z0-9._]+$/,
      'Chỉ dùng chữ thường không dấu, số, dấu chấm hoặc gạch dưới'
    ),
});

/** "Nguyễn Khánh" → "NGUYEN KHANH" (bank holder names have no diacritics). */
export const toBankHolderName = (value: string) =>
  value
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/đ/g, 'd')
    .replace(/Đ/g, 'D')
    .toUpperCase()
    .replace(/[^A-Z ]/g, '')
    .replace(/\s+/g, ' ');

export const bankAccountSchema = z.object({
  bankBin: z.string().min(1, 'Chọn ngân hàng'),
  accountHolder: z.string().trim().min(2, 'Nhập tên chủ tài khoản'),
  accountNumber: z
    .string()
    .transform(v => v.replace(/\s/g, ''))
    .pipe(z.string().regex(/^\d{6,19}$/, 'Số tài khoản gồm 6–19 chữ số')),
});
