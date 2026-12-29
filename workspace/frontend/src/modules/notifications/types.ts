import type { UserBrief, IsoDateTime } from '@/shared/types/domain';

export type NotificationKind =
  | 'poll'
  | 'expense'
  | 'plan_kept'
  | (string & {})
  | 'invitation'
  | 'trip.ended'
  | 'plan.deleted'
  | 'trip.warning'
  | 'trip_updated'
  | 'plan.finalized'
  | 'plan.recalculated'
  | 'group.role_changed'
  | 'trip_invite.revoked'
  | 'declaration_reminder'
  | 'group.member_removed'
  | 'trip_invite.received'
  | 'plan.resuggest_failed'
  | 'friend_request.accepted'
  | 'friend_request.received'
  | 'requirement.budget_too_low';

export type AppNotification = {
  id: string;
  /** Plain text; `**bold**` parts are emphasised in the UI. */
  text: string;
  link: string;
  read: boolean;
  kind: NotificationKind;
  createdAt: IsoDateTime;
  actor?: null | UserBrief;
};
