import { z } from 'zod';

export const createTripSchema = z.object({
  coverUrl: z.string(),
  inviteeIds: z.array(z.string()),
  description: z.string().trim().max(500),
  name: z.string().trim().min(2, 'Đặt tên cho chuyến đi').max(80),
});

export const tripInfoSchema = z
  .object({
    description: z.string().trim().max(500),
    endDate: z.string().min(1, 'Chọn ngày về'),
    startDate: z.string().min(1, 'Chọn ngày đi'),
    name: z.string().trim().min(2, 'Đặt tên cho chuyến đi').max(80),
  })
  .refine(v => v.endDate >= v.startDate, {
    path: ['endDate'],
    message: 'Ngày về phải sau ngày đi',
  });
