import type { ApiErrorBody } from '@/shared/types/api';

import type { Path, FieldValues, UseFormSetError } from 'react-hook-form';

import axios from 'axios';
import { toast } from 'sonner';

const FALLBACK_MESSAGE = 'Đã có lỗi xảy ra. Bạn thử lại sau nhé.';
const NETWORK_MESSAGE =
  'Không kết nối được máy chủ. Kiểm tra mạng rồi thử lại.';

/** One error type for every failed API call. `status` 0 means no response. */
export class ApiError extends Error {
  readonly code?: string;
  readonly status: number;
  readonly details: Record<string, string[]>;

  constructor(
    status: number,
    message: string,
    code?: string,
    details: Record<string, string[]> = {}
  ) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.details = details;
  }

  get isNetwork() {
    return this.status === 0;
  }

  get isValidation() {
    return this.status === 400 || this.status === 422;
  }

  static from(error: unknown): ApiError {
    if (error instanceof ApiError) return error;

    if (axios.isAxiosError(error)) {
      if (!error.response) return new ApiError(0, NETWORK_MESSAGE, 'NETWORK');
      const body = (error.response.data ?? {}) as ApiErrorBody;
      return new ApiError(
        error.response.status,
        body.message || FALLBACK_MESSAGE,
        body.code,
        body.details ?? {}
      );
    }

    return new ApiError(-1, FALLBACK_MESSAGE);
  }
}

/** Show the error as a toast. Use for errors that have no field to attach to. */
export const handleApiError = (error: unknown, fallback?: string) => {
  const apiError = ApiError.from(error);
  toast.error(apiError.status === -1 && fallback ? fallback : apiError.message);
  return apiError;
};

/**
 * Put field errors from Gin's validator onto a react-hook-form form.
 * Returns true when at least one field got an error.
 */
export const applyApiErrorsToForm = <T extends FieldValues>(
  error: unknown,
  setError: UseFormSetError<T>
) => {
  const { details } = ApiError.from(error);
  const fields = Object.entries(details);
  fields.forEach(([field, messages]) => {
    setError(field as Path<T>, { type: 'server', message: messages[0] });
  });
  return fields.length > 0;
};
