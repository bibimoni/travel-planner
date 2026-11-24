import type { UserBrief, IsoDateTime } from '@/shared/types/domain';

export type NotificationKind =
  | 'poll'
  | 'expense'
  | 'plan_kept'
  | 'invitation'
  | 'trip_updated'
  | 'declaration_reminder';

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
