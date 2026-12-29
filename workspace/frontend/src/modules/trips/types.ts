import type { z } from 'zod';
import type { tripInfoSchema, createTripSchema } from './validators';
import type {
  Vnd,
  IsoDate,
  UserBrief,
  GroupRole,
  TripStatus,
  IsoDateTime,
  DeclarationStatus,
} from '@/shared/types/domain';

export type TripSummary = {
  id: string;
  name: string;
  /** Archived (UC-03-0006): everything is read-only and it leaves the active list. */
  archived: boolean;
  myRole: GroupRole;
  status: TripStatus;
  hasUnread: boolean;
  members: UserBrief[];
  keptPlanCount: number;
  confirmedCount: number;
  /** Uploaded cover photo; null = no cover (placeholder shown). */
  coverUrl: null | string;
  endDate: null | IsoDate;
  startDate: null | IsoDate;
  lastActivityAt: IsoDateTime;
  myDeclaration: DeclarationStatus;
  lastMessage?: null | { text: string; authorName: string };
};

export type Trip = TripSummary & {
  location: string;
  /** Sent back with an edit, so a newer change is not overwritten. */
  revision?: string;
  description: string;
  /** The phương án in force, null until one is chốt; demo trips mark the plan instead. */
  scheduleId?: null | string;
  /** Group the trip was created from, if any. */
  sourceGroupName?: null | string;
  /** Why archiving is not possible yet (UC-03-0006 step 2); null when it is allowed. */
  archiveBlockedReason?: null | string;
};

export type TripMember = {
  user: UserBrief;
  role: GroupRole;
  joinedAt: IsoDateTime;
  declaration: DeclarationStatus;
};

export type CreateTripInput = z.infer<typeof createTripSchema>;
export type TripInfoInput = z.infer<typeof tripInfoSchema>;

/** Quick create from the sentence on Trang của tôi. */
export type QuickCreateTripInput = { idea: string };

/** A person the user travelled with before (invite picker). */
export type Contact = UserBrief & {
  email: string;
  fromGroup?: string;
  /** Already invited to the current trip and has not answered. */
  pendingInvite?: boolean;
};

export type PendingInvitation = {
  id: string;
  label: string;
  /** Set for invitations to a specific account (not for links). */
  userId?: string;
  /** A real invitation can wait on several people. */
  userIds?: string[];
  usedCount?: number;
  /** "Hết hạn sau 2 ngày" etc. is derived from these. */
  expiresAt: IsoDateTime;
  kind: 'user' | 'link' | 'email';
};

/** Result of inviting people (UC-04-0001 4.1/4.2): who was invited and who was skipped. */
export type InviteResult = {
  invited: string[];
  skipped: { name: string; userId: string; reason: 'member' | 'pending' }[];
};

export type InviteLink = {
  url: string;
  code: string;
  expiresAt: IsoDateTime;
};

export type LedgerSummary = {
  fundBalance: Vnd;
  expenseTotal: Vnd;
  memberCount: number;
  expenseCount: number;
  contributedCount: number;
  fundHolder: null | UserBrief;
};
