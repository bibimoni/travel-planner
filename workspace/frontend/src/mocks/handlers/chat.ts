import type { Declaration } from '@/modules/declarations/types';
import type {
  PollMessage,
  TextMessage,
  CreatePollInput,
  SendMessageInput,
  PrivateRequestMessage,
} from '@/modules/chat/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

export const MAX_MESSAGE_LENGTH = 2000;

const me = () => findUser(session.userId());

const tripOf = (userId: string, tripId: string) =>
  db.trips.find(t => t.id === tripId && db.membership[userId]?.includes(t.id));

const notMember = () =>
  fail(403, 'Bạn không còn trong chuyến đi này.', 'NOT_A_MEMBER');

const readOnly = () =>
  fail(409, 'Hội thoại đang ở chế độ chỉ đọc nên không gửi được.', 'READ_ONLY');

const isReadOnly = (t: { status: string; archived: boolean }) =>
  t.archived || t.status === 'ended';

const now = () => new Date().toISOString();

/** Very small reading of "/khai-bao …" into a draft declaration (UC-05-0008 step 4). */
const parseDeclaration = (text: string, dates: string[]): Declaration => {
  const budget = text.match(/(\d+)\s*(k|tr|nghìn|triệu)?\s*\/?\s*ngày/i);
  const km = text.match(/(\d+(?:[.,]\d+)?)\s*km/i);
  const kmValue = km ? Number(km[1]!.replace(',', '.')) : null;
  const unit = budget?.[2]?.toLowerCase();
  return {
    note: '',
    places: [],
    status: 'draft',
    freeDates: /rảnh cả/i.test(text) ? dates : [],
    budgetPerDay: budget
      ? Number(budget[1]) *
        (unit === 'tr' || unit === 'triệu' ? 1_000_000 : unit ? 1000 : 1)
      : null,
    // Default: only the owner sees it (FR-13).
    shared: {
      places: false,
      walking: false,
      freeDates: false,
      constraints: false,
      budgetPerDay: false,
    },
    walking:
      kmValue === null
        ? null
        : kmValue <= 1
          ? 'under_1km'
          : kmValue <= 3
            ? 'about_3km'
            : 'over_5km',
    constraints: [
      ...(/không ăn cay/i.test(text) ? ['no_spicy'] : []),
      ...(/trước 22h/i.test(text) ? ['before_22h'] : []),
      ...(/leo.*bậc/i.test(text) ? ['few_stairs'] : []),
      ...(/đông/i.test(text) ? ['avoid_crowds'] : []),
    ],
  };
};

const tripDates = (tripId: string) => {
  const t = db.trips.find(x => x.id === tripId);
  if (!t?.startDate) return [];
  const out: string[] = [];
  const end = new Date(t.endDate ?? t.startDate);
  for (let d = new Date(t.startDate); d <= end; d.setDate(d.getDate() + 1)) {
    out.push(d.toISOString().slice(0, 10));
  }
  return out;
};

export const chatHandlers = [
  http.get(api(ENDPOINTS.TRIPS.MESSAGES(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripOf(user.id, params.tripId as string);
    if (!trip) return notMember();
    // Private requests are shown only to the person who sent them (FR-18):
    // the mock keeps them for the current user only.
    return ok(db.messages[trip.id] ?? []);
  }),

  // UC-05-0004 / 0017 / 0018 + UC-05-0007 (private "/" requests).
  http.post(
    api(ENDPOINTS.TRIPS.MESSAGES(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();

      const input = await body<
        SendMessageInput & {
          attachments?: { name: string; mimeType: string; sizeBytes: number }[];
        }
      >(request);
      const text = (input.text ?? '').trim();
      const files = input.attachments ?? [];
      if (!text && !files.length) {
        return fail(400, 'Hãy nhập nội dung tin nhắn.', 'EMPTY');
      }
      if (text.length > MAX_MESSAGE_LENGTH) {
        return fail(
          400,
          `Tin nhắn dài tối đa ${MAX_MESSAGE_LENGTH} ký tự.`,
          'TOO_LONG'
        );
      }

      const list = (db.messages[trip.id] ??= []);

      // A message starting with "/" is a private request to the system.
      if (text.startsWith('/')) {
        const isDeclare = /^\/khai-bao/i.test(text);
        const message: PrivateRequestMessage = {
          id: id('m'),
          sentAt: now(),
          command: text,
          kind: 'private_request',
          reply: isDeclare
            ? {
                type: 'declaration',
                declaration: parseDeclaration(text, tripDates(trip.id)),
              }
            : {
                type: 'text',
                text: 'HarmoTrek chưa hiểu lệnh này. Thử /khai-bao kèm ngân sách, số km đi bộ hoặc thời gian rảnh.',
              },
        };
        list.push(message);
        persist();
        return ok(message);
      }

      const replied = list.find(m => m.id === input.replyToId);
      if (
        input.replyToId &&
        replied &&
        'deleted' in replied &&
        replied.deleted
      ) {
        return fail(
          409,
          'Tin nhắn bạn trả lời đã bị xóa.',
          'REPLY_TARGET_DELETED'
        );
      }
      const message: TextMessage = {
        text,
        id: id('m'),
        kind: 'text',
        sentAt: now(),
        author: toBrief(user),
        attachments: files.map(f => ({ ...f, url: '#', id: id('f') })),
        replyTo:
          replied && (replied.kind === 'text' || replied.kind === 'event')
            ? {
                id: replied.id,
                text: replied.text.slice(0, 80),
                authorName:
                  replied.kind === 'text'
                    ? replied.author.fullName
                    : 'HarmoTrek',
              }
            : null,
      };
      list.push(message);

      // UC-05-0017 5.1/5.2: notify the author of the original, but not for self or system.
      if (replied?.kind === 'text' && replied.author.id !== user.id) {
        (db.notifications[replied.author.id] ??= []).unshift({
          id: id('n'),
          read: false,
          kind: 'trip_updated',
          actor: toBrief(user),
          createdAt: message.sentAt,
          link: `/trips/${trip.id}`,
          text: `**${user.fullName}** đã trả lời tin nhắn của bạn trong ${trip.name}`,
        });
      }
      trip.lastMessage = {
        authorName: 'Bạn',
        text: text || files[0]?.name || 'Tệp đính kèm',
      };
      trip.lastActivityAt = message.sentAt;
      persist();
      return ok(message);
    }
  ),

  // UC-05-0015: only the author; no edit mark when nothing changed.
  http.patch(
    api(ENDPOINTS.TRIPS.MESSAGE(':tripId', ':messageId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();
      const msg = db.messages[trip.id]?.find(m => m.id === params.messageId);
      if (!msg || msg.kind !== 'text' || msg.author.id !== user.id) {
        return fail(
          403,
          'Bạn chỉ sửa được tin nhắn của chính mình.',
          'FORBIDDEN'
        );
      }
      if (msg.deleted)
        return fail(409, 'Tin nhắn đã bị xóa từ một phiên khác.', 'DELETED');
      const { text } = await body<{ text: string }>(request);
      const next = (text ?? '').trim();
      if (!next)
        return fail(400, 'Nội dung tin nhắn không được để trống.', 'EMPTY');
      if (next.length > MAX_MESSAGE_LENGTH) {
        return fail(
          400,
          `Tin nhắn dài tối đa ${MAX_MESSAGE_LENGTH} ký tự.`,
          'TOO_LONG'
        );
      }
      if (next !== msg.text) {
        msg.text = next;
        msg.edited = true;
      }
      persist();
      return ok(msg);
    }
  ),

  // UC-05-0016: only the author; keeps a placeholder at the same place.
  http.delete(
    api(ENDPOINTS.TRIPS.MESSAGE(':tripId', ':messageId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();
      const msg = db.messages[trip.id]?.find(m => m.id === params.messageId);
      if (!msg || msg.kind !== 'text' || msg.author.id !== user.id) {
        return fail(
          403,
          'Chỉ tác giả xóa được tin nhắn của mình.',
          'FORBIDDEN'
        );
      }
      if (msg.deleted) return fail(409, 'Tin nhắn đã bị xóa.', 'DELETED');
      msg.deleted = true;
      msg.text = '';
      msg.attachments = [];
      persist();
      return ok(null);
    }
  ),

  // UC-05-0011.
  http.post(
    api(ENDPOINTS.TRIPS.POLLS(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();
      const input = await body<CreatePollInput>(request);
      const options = (input.options ?? []).map(o => o.trim()).filter(Boolean);
      if (!input.question?.trim() || options.length < 2) {
        return fail(
          400,
          'Bình chọn cần có câu hỏi và ít nhất hai lựa chọn.',
          'VALIDATION',
          {
            ...(input.question?.trim() ? {} : { question: ['Nhập câu hỏi'] }),
            ...(options.length < 2
              ? { options: ['Cần ít nhất hai lựa chọn'] }
              : {}),
          }
        );
      }
      const closesAt = input.closesAt ?? null;
      if (closesAt && new Date(closesAt).getTime() < Date.now() + 4 * 60_000) {
        return fail(
          400,
          'Thời điểm tự đóng phải sau hiện tại ít nhất 5 phút.',
          'VALIDATION',
          {
            closesAt: ['Chọn một thời điểm trong tương lai'],
          }
        );
      }
      const poll: PollMessage = {
        closesAt,
        id: id('m'),
        kind: 'poll',
        closed: false,
        votedCount: 0,
        totalVotes: 0,
        sentAt: now(),
        pollId: id('poll'),
        author: toBrief(user),
        multiple: input.multiple,
        question: input.question.trim(),
        memberCount: db.members[trip.id]?.length ?? 1,
        options: options.map(label => ({
          label,
          votes: 0,
          id: id('o'),
          votedByMe: false,
        })),
      };
      (db.messages[trip.id] ??= []).push(poll);
      persist();
      return ok(poll);
    }
  ),

  // UC-05-0012: one answer replaces the previous; multi-answer toggles.
  http.post(
    api(ENDPOINTS.TRIPS.VOTE(':tripId', ':pollId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      const { optionIds } = await body<{ optionIds: string[] }>(request);
      const poll = db.messages[trip.id]?.find(
        (m): m is PollMessage => m.kind === 'poll' && m.pollId === params.pollId
      );
      if (!poll)
        return fail(404, 'Không tìm thấy bình chọn.', 'POLL_NOT_FOUND');
      if (poll.closed)
        return fail(
          409,
          'Bình chọn vừa được đóng, phiếu của bạn không được ghi.',
          'POLL_CLOSED'
        );
      const had = poll.options.some(o => o.votedByMe);
      const picks = poll.multiple ? optionIds : optionIds.slice(-1);
      poll.options.forEach(o => {
        if (o.votedByMe) o.votes--;
        o.votedByMe = picks.includes(o.id);
        if (o.votedByMe) o.votes++;
      });
      poll.votedCount += (picks.length ? 1 : 0) - (had ? 1 : 0);
      poll.totalVotes = poll.options.reduce((n, o) => n + o.votes, 0);
      persist();
      return ok(poll);
    }
  ),

  // UC-05-0012 1.2: add an option while open; no empty or duplicate ones.
  http.post(
    api(ENDPOINTS.TRIPS.POLL_OPTIONS(':tripId', ':pollId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      const poll = db.messages[trip.id]?.find(
        (m): m is PollMessage => m.kind === 'poll' && m.pollId === params.pollId
      );
      if (!poll)
        return fail(404, 'Không tìm thấy bình chọn.', 'POLL_NOT_FOUND');
      if (poll.closed) return fail(409, 'Bình chọn đã đóng.', 'POLL_CLOSED');
      const { label } = await body<{ label: string }>(request);
      const text = (label ?? '').trim();
      if (!text) return fail(400, 'Nhập nội dung lựa chọn.', 'EMPTY');
      if (
        poll.options.some(o => o.label.toLowerCase() === text.toLowerCase())
      ) {
        return fail(409, 'Lựa chọn này đã có trong bình chọn.', 'DUPLICATE');
      }
      poll.options.push({
        votes: 0,
        id: id('o'),
        label: text,
        votedByMe: false,
        addedBy: user.fullName,
      });
      persist();
      return ok(poll);
    }
  ),

  // UC-05-0013: creator or Phó nhóm / Trưởng nhóm; posts a result message.
  http.post(
    api(ENDPOINTS.TRIPS.POLL_CLOSE(':tripId', ':pollId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      const list = db.messages[trip.id] ?? [];
      const poll = list.find(
        (m): m is PollMessage => m.kind === 'poll' && m.pollId === params.pollId
      );
      if (!poll)
        return fail(404, 'Không tìm thấy bình chọn.', 'POLL_NOT_FOUND');
      if (poll.closed)
        return fail(409, 'Bình chọn vừa được người khác đóng.', 'POLL_CLOSED');
      if (poll.author.id !== user.id && trip.myRole === 'member') {
        return fail(
          403,
          'Chỉ người tạo bình chọn hoặc Phó nhóm, Trưởng nhóm đóng được.',
          'FORBIDDEN'
        );
      }
      poll.closed = true;
      const summary = poll.votedCount
        ? poll.options.map(o => `${o.label}: ${o.votes}`).join(' · ')
        : 'Chưa có ai bỏ phiếu';
      list.push({
        id: id('m'),
        kind: 'event',
        sentAt: now(),
        text: `Bình chọn “${poll.question}” đã đóng. ${summary}. ${poll.votedCount} người tham gia.`,
      });
      persist();
      return ok(poll);
    }
  ),
];
