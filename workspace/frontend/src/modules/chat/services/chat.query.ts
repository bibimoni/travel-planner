import type { CreatePollInput, SendMessageInput } from '@/modules/chat/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { logoutMatrixClient } from '@/shared/lib/matrix';

import { chatApi, createMatrixSession } from './chat.api';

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

export const useSendMessage = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: SendMessageInput) => chatApi.send(tripId, input),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: chatKeys.messages(tripId) }),
  });
};

export const useCreatePoll = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreatePollInput) => chatApi.createPoll(tripId, input),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: chatKeys.messages(tripId) }),
  });
};

export const useVote = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: chatKeys.messages(tripId) }),
    mutationFn: ({
      pollId,
      optionIds,
    }: {
      pollId: string;
      optionIds: string[];
    }) => chatApi.vote(tripId, pollId, optionIds),
  });
};
