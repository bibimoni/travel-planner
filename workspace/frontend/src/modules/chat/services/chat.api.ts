import type {
  ChatMessage,
  PollMessage,
  CreatePollInput,
  SendMessageInput,
  MatrixLoginTokenResponse,
} from '@/modules/chat/types';

import { api } from '@/shared/lib/api';
import { loginToMatrix } from '@/shared/lib/matrix';
import { ENDPOINTS } from '@/shared/constants/endpoints';

// Gin API signs a short-lived JWT for the signed-in user.
export const getMatrixLoginToken = () =>
  api.post<MatrixLoginTokenResponse>(ENDPOINTS.MATRIX.LOGIN_TOKEN);

export const createMatrixSession = async () => {
  const { token } = await getMatrixLoginToken();
  return await loginToMatrix(token);
};

/**
 * Hội thoại adapter. Today it reads the mock REST endpoints; when chat moves
 * to Matrix, these functions map room events to `ChatMessage` instead and the
 * UI stays the same.
 */
export type OutgoingFile = {
  name: string;
  mimeType: string;
  sizeBytes: number;
};

export const chatApi = {
  list: (tripId: string) =>
    api.get<ChatMessage[]>(ENDPOINTS.TRIPS.MESSAGES(tripId)),
  remove: (tripId: string, messageId: string) =>
    api.delete(ENDPOINTS.TRIPS.MESSAGE(tripId, messageId)),
  closePoll: (tripId: string, pollId: string) =>
    api.post<PollMessage>(ENDPOINTS.TRIPS.POLL_CLOSE(tripId, pollId)),
  createPoll: (tripId: string, input: CreatePollInput) =>
    api.post<PollMessage>(ENDPOINTS.TRIPS.POLLS(tripId), input),
  vote: (tripId: string, pollId: string, optionIds: string[]) =>
    api.post<PollMessage>(ENDPOINTS.TRIPS.VOTE(tripId, pollId), { optionIds }),
  edit: (tripId: string, messageId: string, text: string) =>
    api.patch<ChatMessage>(ENDPOINTS.TRIPS.MESSAGE(tripId, messageId), {
      text,
    }),
  addOption: (tripId: string, pollId: string, label: string) =>
    api.post<PollMessage>(ENDPOINTS.TRIPS.POLL_OPTIONS(tripId, pollId), {
      label,
    }),
  send: (
    tripId: string,
    input: SendMessageInput & { attachments?: OutgoingFile[] }
  ) => api.post<ChatMessage>(ENDPOINTS.TRIPS.MESSAGES(tripId), input),
};
