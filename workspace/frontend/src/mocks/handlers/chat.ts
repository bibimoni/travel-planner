import type {
  PollMessage,
  TextMessage,
  CreatePollInput,
  SendMessageInput,
} from '@/modules/chat/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

export const chatHandlers = [
  http.get(api(ENDPOINTS.TRIPS.MESSAGES(':tripId')), async ({ params }) => {
    if (!session.userId()) return unauthorized();
    return ok(db.messages[params.tripId as string] ?? []);
  }),

  http.post(
    api(ENDPOINTS.TRIPS.MESSAGES(':tripId')),
    async ({ params, request }) => {
      const user = findUser(session.userId());
      if (!user) return unauthorized();
      const tripId = params.tripId as string;
      const input = await body<SendMessageInput>(request);
      const list = (db.messages[tripId] ??= []);
      const replied = list.find(m => m.id === input.replyToId) as
        | undefined
        | TextMessage;
      const message: TextMessage = {
        id: id('m'),
        kind: 'text',
        text: input.text,
        author: toBrief(user),
        sentAt: new Date().toISOString(),
        replyTo: replied && {
          id: replied.id,
          text: replied.text.slice(0, 80),
          authorName: replied.author.fullName,
        },
      };
      list.push(message);
      const trip = db.trips.find(t => t.id === tripId);
      if (trip) {
        trip.lastMessage = { text: input.text, authorName: 'Bạn' };
        trip.lastActivityAt = message.sentAt;
      }
      persist();
      return ok(message);
    }
  ),

  http.post(
    api(ENDPOINTS.TRIPS.POLLS(':tripId')),
    async ({ params, request }) => {
      const user = findUser(session.userId());
      if (!user) return unauthorized();
      const tripId = params.tripId as string;
      const input = await body<CreatePollInput>(request);
      const poll: PollMessage = {
        id: id('m'),
        kind: 'poll',
        closed: false,
        votedCount: 0,
        pollId: id('poll'),
        author: toBrief(user),
        multiple: input.multiple,
        question: input.question,
        sentAt: new Date().toISOString(),
        memberCount: db.members[tripId]?.length ?? 1,
        options: input.options.map(label => ({
          label,
          votes: 0,
          id: id('o'),
          votedByMe: false,
        })),
      };
      (db.messages[tripId] ??= []).push(poll);
      persist();
      return ok(poll);
    }
  ),

  http.post(
    api(ENDPOINTS.TRIPS.VOTE(':tripId', ':pollId')),
    async ({ params, request }) => {
      const { optionIds } = await body<{ optionIds: string[] }>(request);
      const poll = db.messages[params.tripId as string]?.find(
        (m): m is PollMessage => m.kind === 'poll' && m.pollId === params.pollId
      );
      if (!poll)
        return fail(404, 'Không tìm thấy bình chọn.', 'POLL_NOT_FOUND');
      if (poll.closed) return fail(409, 'Bình chọn đã đóng.', 'POLL_CLOSED');
      const hadVoted = poll.options.some(o => o.votedByMe);
      poll.options.forEach(o => {
        if (o.votedByMe) o.votes--;
        o.votedByMe = optionIds.includes(o.id);
        if (o.votedByMe) o.votes++;
      });
      if (!hadVoted && optionIds.length) poll.votedCount++;
      persist();
      return ok(poll);
    }
  ),
];
