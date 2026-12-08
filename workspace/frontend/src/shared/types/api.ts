/**
 * Wire envelope returned by Gin API: `{ success: true, data }` or
 * `{ success: false, code, message, errors }`. Keys arrive in snake_case and
 * are camelized by the axios interceptor, so these types describe the
 * camelCase shape the app sees.
 */
export type ApiResponse<T> = {
  data: T;
  success: boolean;
};

/** Validation rule names Gin puts in `errors` (model.Rule*). */
export type ApiRule =
  | 'INVALID'
  | 'REQUIRED'
  | 'TOO_LONG'
  | 'TOO_SHORT'
  | 'NOT_ALLOWED'
  | 'INVALID_TYPE'
  | 'INVALID_FORMAT';

export type ApiErrorBody = {
  code?: string;
  success?: false;
  message?: string;
  /** Field name (camelCase after transform) → rule. Only on 422 INVALID_INPUT. */
  errors?: Record<string, string | ApiRule>;
};

/** `{ items, page, pageSize, total }` as Gin lists return it. */
export type ApiPage<T> = {
  items: T[];
  page: number;
  total: number;
  pageSize: number;
};

export type PageMeta = {
  page: number;
  total: number;
  pageSize: number;
  totalPage: number;
};

export type Paginated<T> = {
  items: T[];
  meta: PageMeta;
};

export type PageParams = {
  page?: number;
  pageSize?: number;
};
