import type { MatrixRoomAccess } from './matrixActions';

import { useQuery } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

import { createMatrixSession } from './chat.api';

export const MATRIX_SESSION_QUERY_KEY = ['matrix', 'session'] as const;
export const matrixRoomKey = (tripId: string) =>
  ['trips', tripId, 'matrix-room'] as const;

export const useMatrixSession = (enabled: boolean) =>
  useQuery({
    enabled,
    retry: 1,
    gcTime: Infinity,
    staleTime: Infinity,
    refetchOnReconnect: false,
    queryFn: createMatrixSession,
    queryKey: MATRIX_SESSION_QUERY_KEY,
  });

export const useMatrixRoom = (tripId: string, enabled: boolean) =>
  useQuery({
    enabled,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    queryKey: matrixRoomKey(tripId),
    queryFn: () =>
      api.post<MatrixRoomAccess>(ENDPOINTS.TRIPS.MATRIX_JOIN(tripId)),
  });
