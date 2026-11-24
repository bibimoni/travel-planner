import type { AppNotification } from '@/modules/notifications/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

const key = ['notifications'] as const;

export const useNotifications = () =>
  useQuery({
    queryKey: key,
    refetchInterval: 60_000,
    queryFn: () => api.get<AppNotification[]>(ENDPOINTS.NOTIFICATIONS.LIST),
  });

export const useMarkAllRead = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => api.post<null>(ENDPOINTS.NOTIFICATIONS.READ_ALL),
    onSuccess: () =>
      qc.setQueryData<AppNotification[]>(key, list =>
        list?.map(n => ({ ...n, read: true }))
      ),
  });
};
