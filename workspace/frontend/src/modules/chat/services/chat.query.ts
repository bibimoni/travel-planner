import type { CreatePollInput, SendMessageInput } from '@/modules/chat/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { logoutMatrixClient } from '@/shared/lib/matrix';

import { chatApi, type OutgoingFile, createMatrixSession } from './chat.api';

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

export const chatKeys = {
  messages: (tripId: string) => ['trips', tripId, 'messages'] as const,
};

export const useMessages = (tripId: string) =>
  useQuery({
    refetchInterval: 15_000,
    queryKey: chatKeys.messages(tripId),
    queryFn: () => chatApi.list(tripId),
  });

/** Shared by every chat mutation: refresh the list (and the trip's last-message line). */
const useRefresh = (tripId: string) => {
  const qc = useQueryClient();
  return () => {
    qc.invalidateQueries({ queryKey: chatKeys.messages(tripId) });
    qc.invalidateQueries({ queryKey: ['trips', 'list'] });
  };
};

// Errors are shown inline next to the composer, so no automatic toast.
const inline = { skipErrorToast: true };

export const useSendMessage = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (input: SendMessageInput & { attachments?: OutgoingFile[] }) =>
      chatApi.send(tripId, input),
  });

export const useEditMessage = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: ({ id, text }: { id: string; text: string }) =>
      chatApi.edit(tripId, id, text),
  });

export const useDeleteMessage = (tripId: string) =>
  useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: (id: string) => chatApi.remove(tripId, id),
  });

export const useCreatePoll = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (input: CreatePollInput) => chatApi.createPoll(tripId, input),
  });

export const useVote = (tripId: string) =>
  useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: ({
      pollId,
      optionIds,
    }: {
      pollId: string;
      optionIds: string[];
    }) => chatApi.vote(tripId, pollId, optionIds),
  });

export const useAddPollOption = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: ({ label, pollId }: { label: string; pollId: string }) =>
      chatApi.addOption(tripId, pollId, label),
  });

export const useClosePoll = (tripId: string) =>
  useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: (pollId: string) => chatApi.closePoll(tripId, pollId),
  });
