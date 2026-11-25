import type { Paginated, ApiResponse } from '@/shared/types/api';

import axios, { type AxiosRequestConfig } from 'axios';

import { ApiError } from './api-error';
import { ROUTES } from '../constants/routes';
import { ENDPOINTS } from '../constants/endpoints';
import { toCamelCase, toSnakeCase } from './utils';

declare module 'axios' {
  interface AxiosRequestConfig {
    /** Internal: set once a request was retried after a token refresh. */
    _retried?: boolean;
    /** Do not send the user to /login when the session cannot be refreshed. */
    skipAuthRedirect?: boolean;
  }
}

export const API_URL = process.env.NEXT_PUBLIC_API_URL ?? '/api/v1';

/**
 * Session lives in httpOnly cookies set by Gin (access + refresh token),
 * so the browser sends them with `withCredentials` and JS never reads them.
 */
export const http = axios.create({
  timeout: 20_000,
  baseURL: API_URL,
  withCredentials: true,
  headers: { 'Content-Type': 'application/json' },
});

const requestId = () =>
  typeof crypto !== 'undefined' && 'randomUUID' in crypto
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random().toString(16).slice(2)}`;

http.interceptors.request.use(config => {
  config.headers.set('X-Request-ID', requestId());

  if (config.data && !(config.data instanceof FormData)) {
    config.data = toSnakeCase(config.data);
  }
  if (config.params) {
    config.params = toSnakeCase(config.params);
  }
  return config;
});

// One refresh at a time; concurrent 401s wait for the same promise.
let refreshing: null | Promise<void> = null;

const refreshSession = () => {
  refreshing ??= http
    .post(ENDPOINTS.AUTH.REFRESH, undefined, { skipAuthRedirect: true })
    .then(() => undefined)
    .finally(() => {
      refreshing = null;
    });
  return refreshing;
};

const NO_REFRESH = [
  ENDPOINTS.AUTH.LOGIN,
  ENDPOINTS.AUTH.REFRESH,
  ENDPOINTS.AUTH.REGISTER,
  ENDPOINTS.AUTH.REGISTER_COMPLETE,
] as string[];

const redirectToLogin = () => {
  if (typeof window === 'undefined') return;
  const next = window.location.pathname + window.location.search;
  window.location.assign(
    `${ROUTES.AUTH.LOGIN}?next=${encodeURIComponent(next)}`
  );
};

http.interceptors.response.use(
  response => {
    response.data = toCamelCase(response.data);
    return response;
  },
  async error => {
    const config = error.config as undefined | AxiosRequestConfig;
    const status = error.response?.status;

    if (
      status === 401 &&
      config &&
      !config._retried &&
      !NO_REFRESH.includes(config.url ?? '')
    ) {
      try {
        await refreshSession();
        return http({ ...config, _retried: true });
      } catch {
        if (!config.skipAuthRedirect) redirectToLogin();
      }
    }

    if (error.response) error.response.data = toCamelCase(error.response.data);
    return Promise.reject(ApiError.from(error));
  }
);

/** Typed helpers that unwrap the `{ data }` envelope. */
export const api = {
  get: async <T>(url: string, config?: AxiosRequestConfig) =>
    (await http.get<ApiResponse<T>>(url, config)).data.data,

  delete: async <T = void>(url: string, config?: AxiosRequestConfig) =>
    (await http.delete<ApiResponse<T>>(url, config)).data.data,

  put: async <T, B = unknown>(
    url: string,
    body?: B,
    config?: AxiosRequestConfig
  ) => (await http.put<ApiResponse<T>>(url, body, config)).data.data,

  post: async <T, B = unknown>(
    url: string,
    body?: B,
    config?: AxiosRequestConfig
  ) => (await http.post<ApiResponse<T>>(url, body, config)).data.data,

  patch: async <T, B = unknown>(
    url: string,
    body?: B,
    config?: AxiosRequestConfig
  ) => (await http.patch<ApiResponse<T>>(url, body, config)).data.data,

  /** For list endpoints that return `{ data: T[], meta }`. */
  getPage: async <T>(
    url: string,
    config?: AxiosRequestConfig
  ): Promise<Paginated<T>> => {
    const { data: body } = await http.get<ApiResponse<T[]>>(url, config);
    const items = body.data ?? [];
    return {
      items,
      meta: body.meta ?? {
        page: 1,
        totalPage: 1,
        total: items.length,
        pageSize: items.length,
      },
    };
  },
};

export { ApiError, handleApiError, applyApiErrorsToForm } from './api-error';
