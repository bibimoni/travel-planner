import type { AppNotification } from '@/modules/notifications/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

const key = ['notifications'] as const;

/** Newest first. The user cannot mark notifications read by hand (UC-05-0014). */
export const useNotifications = () =>
  useQuery({
    queryKey: key,
    refetchInterval: 60_000,
    queryFn: () => api.get<AppNotification[]>(ENDPOINTS.NOTIFICATIONS.LIST),
  });

/**
 * Opening a notification: the server returns it and marks it read; the list
 * is refreshed. `available: false` means the target is gone or no longer
 * visible to this user.
 */
export const useOpenNotification = () => {
  const qc = useQueryClient();
  return useMutation({
    onSuccess: () => qc.invalidateQueries({ queryKey: key }),
    mutationFn: (id: string) =>
      api.get<AppNotification & { available: boolean }>(
        ENDPOINTS.NOTIFICATIONS.OPEN(id)
      ),
  });
};
