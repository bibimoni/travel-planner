import { z } from 'zod';

const passwordConstraints =
  'Password must be at least 8 characters, one uppercase, one lowercase letter, one number and one special character';

export const loginSchema = z.object({
  email: z.email({ error: 'Invalid Email address' }),
  password: z
    .string()
    .min(8, passwordConstraints)
    .regex(/[A-Z]/, passwordConstraints)
    .regex(/[a-z]/, passwordConstraints)
    .regex(/[0-9]/, passwordConstraints)
    .regex(/[^A-Za-z0-9]/, passwordConstraints),
});
