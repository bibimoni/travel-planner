import type { ApiErrorBody } from '@/shared/types/api';

import type { Path, FieldValues, UseFormSetError } from 'react-hook-form';

import axios from 'axios';
import { toast } from 'sonner';

const FALLBACK_MESSAGE = 'Đã có lỗi xảy ra. Bạn thử lại sau nhé.';
const NETWORK_MESSAGE =
  'Không kết nối được máy chủ. Kiểm tra mạng rồi thử lại.';

const RULE_MESSAGES: Record<string, string> = {
  TOO_LONG: 'Nội dung quá dài',
  INVALID: 'Giá trị chưa hợp lệ',
  TOO_SHORT: 'Nội dung quá ngắn',
  REQUIRED: 'Không được để trống',
  INVALID_TYPE: 'Sai kiểu dữ liệu',
  INVALID_FORMAT: 'Chưa đúng định dạng',
  NOT_ALLOWED: 'Giá trị này không được phép',
};

/** Codes for which Gin still answers in English. */
const CODE_MESSAGES: Record<string, string> = {
  TRIP_ENDED: 'Chuyến đi đã kết thúc.',
  NOT_FOUND: 'Không tìm thấy nội dung này.',
  FORBIDDEN: 'Bạn không có quyền làm việc này.',
  INVALID_INPUT: 'Một số thông tin chưa hợp lệ.',
  TRIP_NOT_FOUND: 'Không tìm thấy chuyến đi này.',
  MALFORMED_REQUEST: 'Yêu cầu gửi đi chưa hợp lệ.',
  UNAUTHENTICATED: 'Bạn cần đăng nhập để tiếp tục.',
  ASSISTANT_BUSY: 'Trợ lý đang bận. Bạn thử lại sau nhé.',
  CONFLICT: 'Dữ liệu vừa thay đổi. Hãy tải lại rồi thử tiếp.',
  UNAVAILABLE: 'Dịch vụ tạm thời gián đoạn. Bạn thử lại sau nhé.',
  ASSISTANT_UNAVAILABLE:
    'Chức năng gợi ý tạm thời gián đoạn. Bạn thử lại sau nhé.',
};

/** Every Vietnamese sentence has a letter outside ASCII. */
const isEnglish = (message = '') => /^[\x20-\x7e]*$/.test(message);

/** Gin sends one rule per field; forms show one message per field. */
const ruleDetails = (errors?: Record<string, string>) =>
  Object.fromEntries(
    Object.entries(errors ?? {}).map(([field, rule]) => [
      field,
      [RULE_MESSAGES[rule] ?? rule],
    ])
  );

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

  /** True when the server rejected the request for this machine-readable code. */
  is(code: string) {
    return this.code === code;
  }

  static from(error: unknown): ApiError {
    if (error instanceof ApiError) return error;

    if (axios.isAxiosError(error)) {
      if (!error.response) return new ApiError(0, NETWORK_MESSAGE, 'NETWORK');
      const body = (error.response.data ?? {}) as ApiErrorBody;
      return new ApiError(
        error.response.status,
        isEnglish(body.message)
          ? (CODE_MESSAGES[body.code ?? ''] ?? FALLBACK_MESSAGE)
          : body.message!,
        body.code,
        ruleDetails(body.errors)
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
