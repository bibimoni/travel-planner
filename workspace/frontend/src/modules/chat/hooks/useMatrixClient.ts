'use client';

import { useMemo, useEffect } from 'react';

import { useQueryClient } from '@tanstack/react-query';

import { getMatrixClient } from '@/shared/lib/matrix';

import {
  useMatrixSession,
  MATRIX_SESSION_QUERY_KEY,
} from '../services/matrix.query';

export const useMatrixClient = (enabled: boolean) => {
  const queryClient = useQueryClient();
  const { data: session, ...sessionQuery } = useMatrixSession(enabled);

  const client = useMemo(() => {
    if (!enabled || !session) return null;

    return getMatrixClient(session, {
      // Refresh failed: get a new login token from Gin API and log in again.
      onSessionExpired: () => {
        void queryClient.refetchQueries({ queryKey: MATRIX_SESSION_QUERY_KEY });
      },
    });
  }, [enabled, session, queryClient]);

  useEffect(() => {
    if (client) void client.startClient({ initialSyncLimit: 30 });
  }, [client]);

  return { client, ...sessionQuery };
};
