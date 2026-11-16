import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { logoutMatrixClient } from '@/shared/lib/matrix';

import { createMatrixSession } from './chat.api';

export const MATRIX_SESSION_QUERY_KEY = ['matrix', 'session'] as const;

export const useMatrixSession = () => {
  return useQuery({
    retry: 1,
    gcTime: Infinity,
    staleTime: Infinity,
    refetchOnReconnect: false,
    queryFn: createMatrixSession,
    queryKey: MATRIX_SESSION_QUERY_KEY,
  });
};

export const useMatrixLogout = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: logoutMatrixClient,
    onSettled: () => {
      queryClient.removeQueries({ queryKey: MATRIX_SESSION_QUERY_KEY });
    },
  });
};
