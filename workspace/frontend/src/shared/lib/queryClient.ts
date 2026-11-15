import ms from 'ms';
import { QueryClient } from '@tanstack/react-query';

const defaultOptions = {
  queries: {
    retry: 1,
    staleTime: ms('5m'),
    refetchOnWindowFocus: false,
  },
};

export const queryClient = new QueryClient({
  defaultOptions,
});
