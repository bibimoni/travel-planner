import type { AxiosAdapter, AxiosRequestConfig } from 'axios';

import { it, expect, describe, afterEach } from 'vitest';

import { http, ApiError } from './api';
import { setAccessToken } from './session';

const authorizationFor = async (headers?: AxiosRequestConfig['headers']) => {
  let authorization: unknown;
  const adapter: AxiosAdapter = async config => {
    authorization = config.headers.get('Authorization');
    return {
      config,
      data: {},
      status: 200,
      headers: {},
      statusText: 'OK',
    };
  };

  await http.get('/test', { adapter, headers });
  return authorization;
};

describe('request authorization', () => {
  afterEach(() => setAccessToken(null));

  it('keeps an explicit Authorization header when a session token exists', async () => {
    setAccessToken('session-token');

    expect(
      await authorizationFor({ Authorization: 'Bearer pasted-token' })
    ).toBe('Bearer pasted-token');
  });

  it('defaults to the session token without an explicit Authorization header', async () => {
    setAccessToken('session-token');

    expect(await authorizationFor()).toBe('Bearer session-token');
  });
});

describe('error messages', () => {
  const refusal = (code: string, message: string) =>
    ApiError.from(
      Object.assign(new Error(), {
        isAxiosError: true,
        response: { status: 409, data: { code, message } },
      })
    ).message;

  it('says in Vietnamese what Gin answers in English', () => {
    expect(refusal('TRIP_ENDED', 'This trip has already ended.')).toBe(
      'Chuyến đi đã kết thúc.'
    );
  });

  it('keeps the Vietnamese reason of the server', () => {
    expect(refusal('FORBIDDEN', 'Chỉ Trưởng nhóm được chốt.')).toBe(
      'Chỉ Trưởng nhóm được chốt.'
    );
  });
});
