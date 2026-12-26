import type { AxiosAdapter } from 'axios';

import { vi } from 'vitest';

import { http } from '@/shared/lib/api';

/** One answer a Gin route gives; `body` replaces the whole `{ success, data }` wrapper. */
export type GinAnswer = {
  body?: object;
  data?: unknown;
  status?: number;
};

/** Answers like Gin, by "METHOD /path"; the body passed in is the JSON sent on the wire. */
export type GinRoute = (body: unknown) => GinAnswer | Promise<GinAnswer>;

export function serveGin(routes: Record<string, GinRoute>) {
  const calls: { url: string; body: unknown; method: string }[] = [];
  const adapter = vi.fn<AxiosAdapter>(async config => {
    const method = (config.method ?? 'GET').toUpperCase();
    const url = config.url ?? '';
    const body = config.data ? JSON.parse(config.data) : undefined;
    calls.push({ url, body, method });
    const route = routes[`${method} ${url}`];
    if (!route) throw new Error(`unexpected ${method} ${url}`);
    const answer = await route(body);
    const response = {
      config,
      headers: {},
      statusText: '',
      status: answer.status ?? 200,
      data: answer.body ?? { success: true, data: answer.data ?? {} },
    };
    if (response.status >= 400)
      throw Object.assign(new Error('refused'), {
        config,
        response,
        isAxiosError: true,
      });
    return response;
  });
  http.defaults.adapter = adapter;
  return {
    sent: (method: string, url: string) =>
      calls
        .filter(call => call.method === method && call.url === url)
        .map(call => call.body),
  };
}
