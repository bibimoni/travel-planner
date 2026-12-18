import { delay, HttpResponse } from 'msw';

import { hasSessionFlag } from '@/shared/lib/session';
import { toSnakeCase, toCamelCase } from '@/shared/lib/utils';

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? '/api/v1';

/** Full URL of a Gin endpoint, for MSW matchers. */
export const api = (path: string) => `${API_URL}${path}`;

/** Respond like Gin: `{ data, message, meta? }` in snake_case. */
export const ok = async <T>(data: T, meta?: Record<string, number>) => {
  await delay(250);
  return HttpResponse.json(
    toSnakeCase({ data, meta, message: 'ok' }) as object
  );
};

export const fail = async (
  status: number,
  message: string,
  code?: string,
  details?: Record<string, string[]>
) => {
  await delay(250);
  return HttpResponse.json(toSnakeCase({ code, message, details }) as object, {
    status,
  });
};

/** Request body in camelCase (the client sends snake_case). */
export const body = async <T>(request: Request) =>
  toCamelCase(await request.json().catch(() => ({}))) as T;

const SESSION_COOKIE = 'accessToken';

/**
 * Mock session. Gin sets httpOnly cookies; MSW runs in the page, so it sets a
 * readable cookie with the same name instead. src/proxy.ts only checks it exists.
 */
export const session = {
  clear: () => {
    document.cookie = `${SESSION_COOKIE}=; path=/; max-age=0`;
  },
  set: (userId: string, remember = true) => {
    const maxAge = remember ? `; max-age=${60 * 60 * 24 * 30}` : '';
    document.cookie = `${SESSION_COOKIE}=mock-${userId}; path=/; samesite=lax${maxAge}`;
  },
  userId: () => {
    const mock = document.cookie
      .split('; ')
      .find(c => c.startsWith(`${SESSION_COOKIE}=`))
      ?.split('=')[1]
      ?.replace(/^mock-/, '');
    // Signed in to the real API: mocked-only pages use the demo traveler.
    return mock ?? (hasSessionFlag() ? 'u-khanh' : undefined);
  },
};

export const unauthorized = () =>
  fail(401, 'Phiên đăng nhập đã hết hạn. Đăng nhập lại nhé.', 'UNAUTHORIZED');

export const id = (prefix: string) =>
  `${prefix}-${Math.random().toString(36).slice(2, 8)}`;

/** ISO date `n` days from today (fixtures stay "upcoming" whenever you run them). */
export const inDays = (n: number) => {
  const d = new Date();
  d.setDate(d.getDate() + n);
  return d.toISOString().slice(0, 10);
};

export const minutesAgo = (n: number) =>
  new Date(Date.now() - n * 60_000).toISOString();
