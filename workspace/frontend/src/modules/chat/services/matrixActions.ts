import type { MatrixClient, TimelineEvents } from 'matrix-js-sdk';
import type { CreatePollInput, SendMessageInput } from '@/modules/chat/types';

import { MsgType, EventType } from 'matrix-js-sdk';

import { ApiError } from '@/shared/lib/api';

import {
  MATRIX_POLL_VOTE,
  MATRIX_POLL_START,
  MATRIX_POLL_CLOSE,
  MATRIX_ATTACHMENTS,
  MATRIX_POLL_OPTION,
} from './matrixTimeline';

export type MatrixRoomAccess = {
  roomId: string;
  readOnly: boolean;
};

export function matrixActions(
  client: null | MatrixClient,
  access?: MatrixRoomAccess
) {
  const ready = () => {
    if (!client || !access)
      throw new ApiError(503, 'Chưa kết nối được hội thoại.');
    if (access.readOnly)
      throw new ApiError(409, 'Hội thoại đang ở chế độ chỉ đọc.');
    return { client, roomId: access.roomId };
  };
  const send = (
    content: { body: string; msgtype: string } & Record<string, unknown>,
    txnId?: string
  ) => {
    const { client, roomId } = ready();
    return client.sendEvent(
      roomId,
      EventType.RoomMessage,
      content as TimelineEvents[EventType.RoomMessage],
      txnId
    );
  };
  return {
    remove: async (id: string) => {
      const { client, roomId } = ready();
      await client.redactEvent(roomId, id);
    },
    addOption: async (id: string, label: string) => {
      await send({ body: label, poll_id: id, msgtype: MATRIX_POLL_OPTION });
    },
    closePoll: async (id: string) => {
      await send({
        poll_id: id,
        body: 'Đã đóng bình chọn',
        msgtype: MATRIX_POLL_CLOSE,
      });
    },
    vote: async (id: string, optionIds: string[]) => {
      await send({
        poll_id: id,
        body: 'Đã bỏ phiếu',
        option_ids: optionIds,
        msgtype: MATRIX_POLL_VOTE,
      });
    },
    createPoll: async (input: CreatePollInput) => {
      await send({
        body: input.question,
        options: input.options,
        multiple: input.multiple,
        closes_at: input.closesAt,
        msgtype: MATRIX_POLL_START,
      });
    },
    edit: async (id: string, body: string) => {
      const { client, roomId } = ready();
      const original = client.getRoom(roomId)?.findEventById(id);
      if (
        original?.getSender() !== client.getUserId() ||
        original?.isRedacted()
      ) {
        throw new ApiError(409, 'Tin nhắn này không còn sửa được.');
      }
      await send({
        body: `* ${body}`,
        msgtype: MsgType.Text,
        'm.new_content': { body, msgtype: MsgType.Text },
        'm.relates_to': { event_id: id, rel_type: 'm.replace' },
      });
    },
    sendMessage: async (
      input: SendMessageInput & { files: File[]; transactionId?: string }
    ) => {
      const { client } = ready();
      const attachments = await Promise.all(
        input.files.map(async file => {
          const uploaded = await client.uploadContent(file, {
            includeFilename: true,
          });
          return {
            name: file.name,
            size: file.size,
            mimetype: file.type,
            url: uploaded.content_uri,
          };
        })
      );
      await send(
        {
          body: input.text,
          msgtype: MsgType.Text,
          ...(attachments.length ? { [MATRIX_ATTACHMENTS]: attachments } : {}),
          ...(input.replyToId
            ? {
                'm.relates_to': {
                  'm.in_reply_to': { event_id: input.replyToId },
                },
              }
            : {}),
        },
        input.transactionId
      );
    },
  };
}
