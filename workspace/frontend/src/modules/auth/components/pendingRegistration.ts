import type { RegisterResult } from '@/modules/auth/types';

type Pending = RegisterResult & { sentAt?: number; next?: null | string };

const KEY = 'harmotrek.pendingRegistration';

/** Hands the verification id from the register screen to the OTP screen. */
export const pendingRegistration = {
  clear: () => sessionStorage.removeItem(KEY),
  save: (value: Pending) =>
    sessionStorage.setItem(
      KEY,
      JSON.stringify({ ...value, sentAt: Date.now() })
    ),
  load: (): null | Pending => {
    try {
      return JSON.parse(sessionStorage.getItem(KEY) ?? 'null');
    } catch {
      return null;
    }
  },
};
