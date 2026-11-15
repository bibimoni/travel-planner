'use client';

import { useMemo } from 'react';

import { useQueryClient } from '@tanstack/react-query';

import { getMatrixClient } from '@/shared/lib/matrix';

import {
  useMatrixSession,
  MATRIX_SESSION_QUERY_KEY,
} from '../services/chat.query';

// Returns the shared MatrixClient once the session is ready (not started yet).
export const useMatrixClient = () => {
  const queryClient = useQueryClient();
  const { data: session, ...sessionQuery } = useMatrixSession();

  const client = useMemo(() => {
    if (!session) return null;

    return getMatrixClient(session, {
      // Refresh failed: get a new login token from Gin API and log in again.
      onSessionExpired: () => {
        void queryClient.refetchQueries({ queryKey: MATRIX_SESSION_QUERY_KEY });
      },
    });
  }, [session, queryClient]);

  return { client, ...sessionQuery };
};
