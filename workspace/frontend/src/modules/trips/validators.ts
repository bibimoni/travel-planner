import { z } from 'zod';

export const createTripSchema = z
  .object({
    endDate: z.string(),
    startDate: z.string(),
    coverUrl: z.string().nullable(),
    inviteeIds: z.array(z.string()),
    description: z.string().trim().max(500),
    name: z.string().trim().min(2, 'Đặt tên cho chuyến đi').max(80),
  })
  .refine(v => !v.startDate === !v.endDate, {
    path: ['endDate'],
    message: 'Chọn cả ngày đi và ngày về',
  })
  .refine(v => !v.startDate || !v.endDate || v.endDate >= v.startDate, {
    path: ['endDate'],
    message: 'Ngày về phải sau ngày đi',
  });

/** UC-03-0001: the name must not be empty (FR-93). Dates are both set or both empty. */
export const tripInfoSchema = z
  .object({
    endDate: z.string(),
    startDate: z.string(),
    coverUrl: z.string().nullable(),
    description: z.string().trim().max(500),
    name: z.string().trim().min(2, 'Đặt tên cho chuyến đi').max(80),
  })
  .refine(v => !v.startDate === !v.endDate, {
    path: ['endDate'],
    message: 'Chọn cả ngày đi và ngày về',
  })
  .refine(v => !v.startDate || v.endDate >= v.startDate, {
    path: ['endDate'],
    message: 'Ngày về phải sau ngày đi',
  });
