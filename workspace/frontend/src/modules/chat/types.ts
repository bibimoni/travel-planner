import type { KeptPlan } from '@/modules/plans/types';
import type { Adjustment } from '@/modules/tracking/types';
import type { Declaration } from '@/modules/declarations/types';
import type { UserBrief, IsoDateTime } from '@/shared/types/domain';

export type MatrixLoginTokenResponse = {
  token: string;
};

export type ChatPlanReference = Pick<KeptPlan, 'id' | 'title'> & {
  label?: string;
};

/**
 * UI model of the hội thoại. The source will be Matrix room events
 * (src/shared/lib/matrix.ts); until then the mock API returns this shape.
 *
 * Message text may contain references (CONTEXT.md "Tham chiếu"):
 * `@[Minh Anh](user:u1)`, `#[Cà phê trứng](place:p2)`, `![Phương án A](plan:a)`.
 */
type Base = { id: string; sentAt: IsoDateTime };

export type Attachment = {
  id: string;
  url: string;
  name: string;
  mimeType: string;
  sizeBytes: number;
};

export type TextMessage = Base & {
  kind: 'text';
  text: string;
  edited?: boolean;
  author: UserBrief;
  deleted?: boolean;
  attachments?: Attachment[];
  replyTo?: null | { id: string; text: string; authorName: string };
};

export type SystemEvent = Base & { text: string; kind: 'event' };

export type PollOption = {
  id: string;
  label: string;
  votes: number;
  votedByMe: boolean;
  /** Set when a member added the option after the poll opened (UC-05-0012 1.2). */
  addedBy?: null | string;
};

export type PollMessage = Base & {
  kind: 'poll';
  pollId: string;
  closed: boolean;
  question: string;
  author: UserBrief;
  multiple: boolean;
  votedCount: number;
  memberCount: number;
  /** Total votes cast; with multiple answers it can exceed `votedCount`. */
  totalVotes?: number;
  options: PollOption[];
  closesAt?: null | IsoDateTime;
};

export type PlanKeptMessage = Base & {
  plan: KeptPlan;
  kind: 'plan_kept';
  author: UserBrief;
};

/** Yêu cầu hệ thống: only the sender sees it ("Chỉ mình bạn thấy"). */
export type PrivateRequestMessage = Base & {
  command: string;
  kind: 'private_request';
  reply:
    | { type: 'text'; text: string }
    | { type: 'declaration'; declaration: Declaration };
};

export type PrivateSuggestionMessage = Base & {
  text: string;
  note?: null | string;
  kind: 'private_suggestion';
};

/** A posted adjustment proposal (UC-08-0003); opens for Trưởng nhóm (UC-08-0004). */
export type AdjustmentMessage = Base & {
  author: UserBrief;
  kind: 'adjustment';
  adjustment: Pick<Adjustment, 'id' | 'scope' | 'status' | 'changes'>;
};

export type ChatMessage =
  | TextMessage
  | SystemEvent
  | PollMessage
  | PlanKeptMessage
  | AdjustmentMessage
  | PrivateRequestMessage
  | PrivateSuggestionMessage;

export type SendMessageInput = {
  text: string;
  attachmentIds?: string[];
  replyToId?: null | string;
};

export type CreatePollInput = {
  question: string;
  options: string[];
  multiple: boolean;
  /** When the poll closes by itself (UC-05-0012 1.1); null = only closed by hand. */
  closesAt: null | string;
};
