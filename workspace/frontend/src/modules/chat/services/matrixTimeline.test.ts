import { it, expect } from 'vitest';
import { MatrixEvent } from 'matrix-js-sdk';

import {
  MATRIX_POLL_VOTE,
  MATRIX_POLL_START,
  MATRIX_POLL_CLOSE,
  MATRIX_ATTACHMENTS,
  MATRIX_POLL_OPTION,
  projectMatrixTimeline,
} from './matrixTimeline';

const time = Date.parse('2026-12-14T05:00:00Z');
const alice = '@alice:harmotrek.local';
const bob = '@bob:harmotrek.local';
const members = [
  {
    role: 'leader' as const,
    user: { id: 'alice', fullName: 'An', username: 'alice' },
  },
  {
    role: 'member' as const,
    user: { id: 'bob', username: 'bob', fullName: 'Bình' },
  },
];

const event = (id: string, sender: string, after: number, content: object) =>
  new MatrixEvent({
    sender,
    content,
    event_id: id,
    type: 'm.room.message',
    origin_server_ts: time + after,
  });

it('uses Matrix sender identity for edits and preserves replies, attachments and notices', () => {
  const messages = projectMatrixTimeline(
    [
      event('$start', alice, 0, { msgtype: 'm.text', body: 'Đi lúc 8 giờ' }),
      event('$edit', alice, 1, {
        msgtype: 'm.text',
        'm.new_content': { body: 'Đi lúc 9 giờ' },
        'm.relates_to': { event_id: '$start', rel_type: 'm.replace' },
      }),
      event('$spoof', bob, 2, {
        msgtype: 'm.text',
        'm.new_content': { body: 'Đi lúc 10 giờ' },
        'm.relates_to': { event_id: '$start', rel_type: 'm.replace' },
      }),
      event('$reply', bob, 3, {
        msgtype: 'm.text',
        body: 'Mình mang theo bản đồ',
        'm.relates_to': { 'm.in_reply_to': { event_id: '$start' } },
        [MATRIX_ATTACHMENTS]: [
          { size: 40, name: 'Bản đồ.pdf', url: 'mxc://harmotrek.local/map' },
        ],
      }),
      event('$system', '@harmotrek-server:harmotrek.local', 4, {
        msgtype: 'm.notice',
        body: 'Đã giữ phương án',
      }),
    ],
    alice,
    members,
    time + 5
  );
  expect(messages).toMatchObject([
    {
      id: '$start',
      edited: true,
      text: 'Đi lúc 9 giờ',
      author: { id: 'alice' },
    },
    {
      id: '$reply',
      attachments: [{ name: 'Bản đồ.pdf' }],
      replyTo: { id: '$start', authorName: 'An', text: 'Đi lúc 9 giờ' },
    },
    { id: '$system', kind: 'event', text: 'Đã giữ phương án' },
  ]);
});

it('updates votes by sender and ignores later votes after an authorized close', () => {
  const messages = projectMatrixTimeline(
    [
      event('$poll', alice, 0, {
        body: 'Đi đâu?',
        msgtype: MATRIX_POLL_START,
        options: ['Hồ Gươm', 'Phố cổ'],
      }),
      event('$option', bob, 1, {
        poll_id: '$poll',
        body: 'Văn Miếu',
        msgtype: MATRIX_POLL_OPTION,
      }),
      event('$vote', bob, 2, {
        poll_id: '$poll',
        option_ids: ['$poll:0'],
        msgtype: MATRIX_POLL_VOTE,
      }),
      event('$denied', bob, 3, {
        poll_id: '$poll',
        msgtype: MATRIX_POLL_CLOSE,
      }),
      event('$revised', bob, 4, {
        poll_id: '$poll',
        option_ids: ['$option'],
        msgtype: MATRIX_POLL_VOTE,
      }),
      event('$close', alice, 5, {
        poll_id: '$poll',
        msgtype: MATRIX_POLL_CLOSE,
      }),
      event('$late', bob, 6, {
        option_ids: [],
        poll_id: '$poll',
        msgtype: MATRIX_POLL_VOTE,
      }),
    ],
    bob,
    members,
    time + 7
  );
  expect(messages).toMatchObject([
    {
      kind: 'poll',
      closed: true,
      votedCount: 1,
      options: [
        { votes: 0 },
        { votes: 0 },
        { votes: 1, votedByMe: true, label: 'Văn Miếu' },
      ],
    },
  ]);
});
