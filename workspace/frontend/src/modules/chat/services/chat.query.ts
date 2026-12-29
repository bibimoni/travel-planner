import type { MatrixRoomAccess } from './matrixActions';
import type { CreatePollInput, SendMessageInput } from '@/modules/chat/types';

import { useState, useEffect } from 'react';

import { MatrixError } from 'matrix-js-sdk';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { ApiError } from '@/shared/lib/api';
import { isGinTripId } from '@/modules/trips/tripId';
import { getActiveMatrixClient } from '@/shared/lib/matrix';
import { useTripMembers } from '@/modules/trips/services/trips.query';

import { matrixActions } from './matrixActions';
import { projectMatrixTimeline } from './matrixTimeline';
import { useMatrixClient } from '../hooks/useMatrixClient';
import { useMatrixRoom, matrixRoomKey } from './matrix.query';
import { useMatrixTimeline } from '../hooks/useMatrixTimeline';

export function useMessages(tripId: string) {
  const available = isGinTripId(tripId);
  const matrix = useMatrixClient(available);
  const room = useMatrixRoom(tripId, available && Boolean(matrix.client));
  const members = useTripMembers(tripId, available);
  const timeline = useMatrixTimeline(matrix.client, room.data?.roomId);
  const isError =
    matrix.isError || room.isError || (!timeline.events && timeline.isError);
  const [now, setNow] = useState(() => Date.now());
  const data =
    timeline.events &&
    projectMatrixTimeline(
      timeline.events,
      matrix.client?.getUserId() ?? '',
      members.data ?? [],
      now
    );
  // Someone who joined after the member list was loaded: fetch it again.
  const known = new Set(members.data?.map(m => m.user.id));
  const unknown = (data ?? [])
    .flatMap(m =>
      m.kind === 'text' && !known.has(m.author.id) ? [m.author.id] : []
    )
    .sort()
    .join();
  const refetchMembers = members.refetch;
  useEffect(() => {
    if (unknown) void refetchMembers();
  }, [unknown, refetchMembers]);
  const nextClose = Math.min(
    ...(data ?? []).flatMap(message =>
      message.kind === 'poll' && !message.closed && message.closesAt
        ? [Date.parse(message.closesAt)]
        : []
    )
  );
  useEffect(() => {
    if (!Number.isFinite(nextClose)) return;
    const timer = setTimeout(
      () => setNow(Date.now()),
      Math.min(2_147_483_647, Math.max(0, nextClose - Date.now()))
    );
    return () => clearTimeout(timer);
  }, [nextClose, now]);
  return {
    ...timeline,
    data,
    isError,
    available,
    readOnly: room.data?.readOnly ?? false,
    isPending: available && !isError && !timeline.events,
    refetch: () => {
      if (matrix.isError) void matrix.refetch();
      else matrix.client?.retryImmediately();
      void room.refetch();
    },
  };
}

function useChatActions(tripId: string) {
  const client = useQueryClient();
  return () =>
    matrixActions(
      getActiveMatrixClient(),
      client.getQueryData<MatrixRoomAccess>(matrixRoomKey(tripId))
    );
}

async function matrixMutation(action: Promise<void>) {
  try {
    await action;
  } catch (error) {
    if (error instanceof ApiError) throw error;
    if (error instanceof MatrixError && error.errcode === 'M_FORBIDDEN') {
      throw new ApiError(
        403,
        'Bạn không còn quyền thực hiện thao tác này trong hội thoại.'
      );
    }
    throw new ApiError(503, 'Chưa đồng bộ được thay đổi với hội thoại.');
  }
}

const inline = { skipErrorToast: true };

export const useSendMessage = (tripId: string) => {
  const matrix = useChatActions(tripId);
  return useMutation({
    meta: inline,
    mutationFn: (
      input: SendMessageInput & { files: File[]; transactionId: string }
    ) => matrixMutation(matrix().sendMessage(input)),
  });
};

export const useDeleteMessage = (tripId: string) => {
  const matrix = useChatActions(tripId);
  return useMutation({
    mutationFn: (id: string) => matrixMutation(matrix().remove(id)),
  });
};

export const useCreatePoll = (tripId: string) => {
  const matrix = useChatActions(tripId);
  return useMutation({
    meta: inline,
    mutationFn: (input: CreatePollInput) =>
      matrixMutation(matrix().createPoll(input)),
  });
};

export const useVote = (tripId: string) => {
  const matrix = useChatActions(tripId);
  return useMutation({
    mutationFn: ({
      pollId,
      optionIds,
    }: {
      pollId: string;
      optionIds: string[];
    }) => matrixMutation(matrix().vote(pollId, optionIds)),
  });
};

export const useAddPollOption = (tripId: string) => {
  const matrix = useChatActions(tripId);
  return useMutation({
    meta: inline,
    mutationFn: ({ label, pollId }: { label: string; pollId: string }) =>
      matrixMutation(matrix().addOption(pollId, label)),
  });
};

export const useClosePoll = (tripId: string) => {
  const matrix = useChatActions(tripId);
  return useMutation({
    mutationFn: (pollId: string) => matrixMutation(matrix().closePoll(pollId)),
  });
};
