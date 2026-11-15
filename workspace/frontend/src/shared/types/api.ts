export type ApiResponse<T> = {
  data: T;
  error?: string;
  message: string;
};

export type ApiErrorResponse = {
  message: string;
  details: Record<string, string[]>;
};

export type PaginatedResponse<T> = {
  data: T[];
  error?: string;
  message?: string;
  meta?: {
    page?: number;
    total?: number;
    pageSize?: number;
    totalPage?: number;
  };
};
