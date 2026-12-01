import ms from 'ms';
import { QueryClient, MutationCache } from '@tanstack/react-query';

import { ApiError, handleApiError } from './api-error';

declare module '@tanstack/react-query' {
  interface Register {
    defaultError: ApiError;
    mutationMeta: {
      /** Set when the caller shows the error itself (e.g. on form fields). */
      skipErrorToast?: boolean;
    };
  }
}

export const makeQueryClient = () =>
  new QueryClient({
    mutationCache: new MutationCache({
      onError: (error, _vars, _ctx, mutation) => {
        if (!mutation.meta?.skipErrorToast) handleApiError(error);
      },
    }),
    defaultOptions: {
      queries: {
        staleTime: ms('1m'),
        refetchOnWindowFocus: false,
        // 4xx will not change on retry; only retry network/5xx once.
        retry: (count, error) =>
          count < 1 && (error.isNetwork || error.status >= 500),
      },
    },
  });
