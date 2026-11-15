import z from 'zod';

import { loginSchema } from './validators/loginSchema';

export type LoginInput = z.infer<typeof loginSchema>;
