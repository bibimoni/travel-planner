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
  coverUrl: string;
  myRole: GroupRole;
  status: TripStatus;
  hasUnread: boolean;
  members: UserBrief[];
  keptPlanCount: number;
  confirmedCount: number;
  endDate: null | IsoDate;
  startDate: null | IsoDate;
  lastActivityAt: IsoDateTime;
  myDeclaration: DeclarationStatus;
  lastMessage?: null | { text: string; authorName: string };
};

export type Trip = TripSummary & {
  location: string;
  description: string;
  /** Group the trip was created from, if any. */
  sourceGroupName?: null | string;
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
  usedCount?: number;
  /** "Hết hạn sau 2 ngày" etc. is derived from these. */
  expiresAt: IsoDateTime;
  kind: 'user' | 'link' | 'email';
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
