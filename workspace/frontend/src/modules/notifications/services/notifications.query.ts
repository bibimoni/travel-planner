import type { AppNotification } from '@/modules/notifications/types';

import { useEffect } from 'react';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { streamSse } from '@/shared/lib/sse';
import { ENDPOINTS } from '@/shared/constants/endpoints';

const key = ['notifications'] as const;

/** Gin's `{ id, type, title, body, link, read, createdAt }`. */
type WireNotification = {
  id: string;
  type: string;
  body: string;
  link: string;
  title: string;
  read: boolean;
  createdAt: string;
};

const toNotification = (n: WireNotification): AppNotification => ({
  id: n.id,
  actor: null,
  link: n.link,
  read: n.read,
  createdAt: n.createdAt,
  kind: n.type as AppNotification['kind'],
  text: n.body ? `**${n.title}** ${n.body}` : n.title,
});

/** Newest first. The user cannot mark notifications read by hand (UC-05-0014). */
export const useNotifications = () =>
  useQuery({
    queryKey: key,
    refetchInterval: 5 * 60_000,
    queryFn: async () =>
      (
        await api.getPage<WireNotification>(ENDPOINTS.NOTIFICATIONS.LIST, {
          params: { page: 1, pageSize: 50 },
        })
      ).items.map(toNotification),
  });

/** Live updates: Gin pushes each new notification over SSE; refetch the list when one arrives. */
export const useNotificationStream = () => {
  const qc = useQueryClient();
  useEffect(() => {
    const controller = new AbortController();
    void streamSse(
      ENDPOINTS.NOTIFICATIONS.STREAM,
      () => {
        for (const queryKey of [
          key,
          ['friends'],
          ['invitations'],
          ['contacts'],
        ])
          void qc.invalidateQueries({ queryKey });
      },
      controller.signal
    );
    return () => controller.abort();
  }, [qc]);
};

/**
 * Opening a notification: the server returns it and marks it read; the list
 * is refreshed. `available: false` means the target is gone or no longer
 * visible to this user.
 */
export const useOpenNotification = () => {
  const qc = useQueryClient();
  return useMutation({
    onSuccess: () => qc.invalidateQueries({ queryKey: key }),
    mutationFn: async (id: string) => {
      const { available, ...rest } = await api.post<
        WireNotification & { available: boolean }
      >(ENDPOINTS.NOTIFICATIONS.OPEN(id));
      return { ...toNotification(rest), available };
    },
  });
};
