/**
 * Wire envelope returned by Gin API (see docs/api-contract.md).
 * Keys arrive in snake_case and are camelized by the axios interceptor,
 * so these types describe the camelCase shape the app sees.
 */
export type ApiResponse<T> = {
  data: T;
  meta?: PageMeta;
  message?: string;
};

export type ApiErrorBody = {
  code?: string;
  message?: string;
  /** Field name (camelCase after transform) → messages. */
  details?: Record<string, string[]>;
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
