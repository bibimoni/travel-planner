import type { z } from 'zod';
import type { bankAccountSchema, profileInfoSchema } from './validators';

export type Bank = {
  /** NAPAS BIN, used to build VietQR. */
  bin: string;
  code: string;
  shortName: string;
};

export type BankAccount = {
  bankBin: string;
  accountNumber: string;
  accountHolder: string;
};

export type ProfileInfoInput = z.infer<typeof profileInfoSchema>;
export type BankAccountInput = z.infer<typeof bankAccountSchema>;
