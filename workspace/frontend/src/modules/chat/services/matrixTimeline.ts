import type { MatrixEvent } from 'matrix-js-sdk';
import type { UserBrief, GroupRole } from '@/shared/types/domain';
import type {
  Attachment,
  ChatMessage,
  PollMessage,
} from '@/modules/chat/types';

export const MATRIX_ATTACHMENTS = 'org.harmotrek.attachments';
export const MATRIX_POLL_START = 'org.harmotrek.poll.start';
export const MATRIX_POLL_VOTE = 'org.harmotrek.poll.vote';
export const MATRIX_POLL_OPTION = 'org.harmotrek.poll.option';
export const MATRIX_POLL_CLOSE = 'org.harmotrek.poll.close';

export const matrixLocalpart = (mxid: string) =>
  /^@([^:]+):/.exec(mxid)?.[1] ?? mxid;

const text = (value: unknown) => (typeof value === 'string' ? value : '');

function matrixAttachments(event: MatrixEvent): Attachment[] {
  const content = event.getOriginalContent();
  const items: unknown[] = Array.isArray(content[MATRIX_ATTACHMENTS])
    ? content[MATRIX_ATTACHMENTS]
    : [
        {
          url: content.url,
          name: content.filename ?? content.body,
          ...content.info,
        },
      ];
  return items.flatMap((item, index) => {
    if (!item || typeof item !== 'object') return [];
    const { url, name, size, mimetype } = item as Record<string, unknown>;
    if (typeof url !== 'string' || !url.startsWith('mxc://')) return [];
    return [
      {
        url,
        mimeType: text(mimetype),
        id: `${event.getId()}:${index}`,
        name: text(name) || 'Tệp đính kèm',
        sizeBytes: typeof size === 'number' && Number.isFinite(size) ? size : 0,
      },
    ];
  });
}

type Member = { user: UserBrief; role: GroupRole };

export function projectMatrixTimeline(
  events: MatrixEvent[],
  myMxid: string,
  members: Member[],
  now: number
): ChatMessage[] {
  const memberByID = new Map(members.map(member => [member.user.id, member]));
  const author = (event: MatrixEvent): UserBrief => {
    const id = matrixLocalpart(event.getSender() ?? '');
    return (
      memberByID.get(id)?.user ?? {
        id,
        username: id,
        // Matrix names an account after its id until the profile is known.
        fullName:
          event.sender?.name && !event.sender.name.includes(id)
            ? event.sender.name
            : 'Thành viên',
      }
    );
  };
  const byID = new Map(events.map(event => [event.getId(), event]));
  const edits = new Map<string, MatrixEvent>();
  const ordered = events.filter(
    event => event.getType() === 'm.room.message' && !event.status
  );

  for (const event of ordered) {
    if (event.isRedacted()) continue;
    const targetID = event.getRelation()?.event_id;
    if (event.getRelation()?.rel_type !== 'm.replace' || !targetID) continue;
    const original = byID.get(targetID);
    if (original?.getSender() !== event.getSender()) continue;
    if (typeof event.getOriginalContent()['m.new_content']?.body !== 'string')
      continue;
    if ((edits.get(targetID)?.getTs() ?? -Infinity) <= event.getTs())
      edits.set(targetID, event);
  }

  const polls = new Map<
    string,
    { message: PollMessage; votes: Map<string, string[]> }
  >();
  const messages: ChatMessage[] = [];
  for (const event of ordered) {
    const id = event.getId();
    if (!id || event.getRelation()?.rel_type === 'm.replace') continue;
    const sentAt = new Date(event.getTs()).toISOString();
    const content = event.getOriginalContent();
    const sender = event.getSender() ?? '';
    const user = author(event);
    const deleted = event.isRedacted();
    if (!deleted && content.msgtype === MATRIX_POLL_START) {
      const options = Array.isArray(content.options)
        ? content.options.filter(
            (option: unknown): option is string =>
              typeof option === 'string' && option.trim().length > 0
          )
        : [];
      const question = text(content.body).trim();
      if (!question || options.length < 2) continue;
      const closesAt = text(content.closes_at);
      const message: PollMessage = {
        id,
        sentAt,
        question,
        pollId: id,
        kind: 'poll',
        author: user,
        votedCount: 0,
        closed: false,
        multiple: content.multiple === true,
        memberCount: Math.max(members.length, 1),
        closesAt: Number.isFinite(Date.parse(closesAt)) ? closesAt : null,
        options: options.map((label, i) => ({
          label,
          votes: 0,
          id: `${id}:${i}`,
          votedByMe: false,
        })),
      };
      polls.set(id, { message, votes: new Map() });
      messages.push(message);
      continue;
    }
    if (
      !deleted &&
      [MATRIX_POLL_VOTE, MATRIX_POLL_CLOSE, MATRIX_POLL_OPTION].includes(
        text(content.msgtype)
      )
    ) {
      const poll = polls.get(text(content.poll_id));
      if (!poll || poll.message.closed) continue;
      const { votes, message } = poll;
      if (message.closesAt && event.getTs() >= Date.parse(message.closesAt))
        continue;
      if (content.msgtype === MATRIX_POLL_CLOSE) {
        const role = memberByID.get(user.id)?.role;
        if (
          message.author.id === user.id ||
          role === 'leader' ||
          role === 'deputy'
        )
          message.closed = true;
      } else if (content.msgtype === MATRIX_POLL_OPTION) {
        const label = text(content.body).trim();
        if (
          label &&
          !message.options.some(
            option => option.label.toLowerCase() === label.toLowerCase()
          )
        ) {
          message.options.push({
            id,
            label,
            votes: 0,
            votedByMe: false,
            addedBy: user.fullName,
          });
        }
      } else if (Array.isArray(content.option_ids)) {
        const chosen = message.options
          .filter(option => content.option_ids.includes(option.id))
          .map(option => option.id);
        votes.set(sender, message.multiple ? chosen : chosen.slice(0, 1));
      }
      continue;
    }
    if (
      !deleted &&
      content.msgtype === 'm.notice' &&
      matrixLocalpart(sender) === 'harmotrek-server'
    ) {
      messages.push({ id, sentAt, kind: 'event', text: text(content.body) });
      continue;
    }
    if (
      !deleted &&
      ![
        'm.text',
        'm.file',
        'm.image',
        'm.video',
        'm.audio',
        'm.notice',
      ].includes(text(content.msgtype))
    )
      continue;
    const edit = edits.get(id);
    const replyID = text(content['m.relates_to']?.['m.in_reply_to']?.event_id);
    const reply = byID.get(replyID);
    const replyBody = text(
      edits.get(replyID)?.getOriginalContent()['m.new_content']?.body ??
        reply?.getOriginalContent().body
    );
    messages.push({
      id,
      sentAt,
      deleted,
      kind: 'text',
      author: user,
      edited: Boolean(edit),
      attachments: deleted ? [] : matrixAttachments(event),
      text: deleted
        ? ''
        : text(
            edit?.getOriginalContent()['m.new_content']?.body ?? content.body
          ),
      replyTo:
        !deleted && replyID
          ? {
              id: replyID,
              authorName: reply ? author(reply).fullName : 'Thành viên',
              text: reply?.isRedacted()
                ? 'Tin nhắn đã bị xóa'
                : replyBody.slice(0, 80) || 'Tin nhắn trước đó',
            }
          : undefined,
    });
  }

  for (const { votes, message } of polls.values()) {
    for (const option of message.options) {
      option.votes = [...votes.values()].filter(ids =>
        ids.includes(option.id)
      ).length;
      option.votedByMe = votes.get(myMxid)?.includes(option.id) ?? false;
    }
    message.votedCount = [...votes.values()].filter(ids => ids.length).length;
    message.totalVotes = message.options.reduce(
      (sum, option) => sum + option.votes,
      0
    );
    message.closed ||= Boolean(
      message.closesAt && now >= Date.parse(message.closesAt)
    );
  }
  return messages;
}
