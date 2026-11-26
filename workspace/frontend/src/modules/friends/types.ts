import type { UserBrief, IsoDateTime } from '@/shared/types/domain';

export type Friend = {
  user: UserBrief;
  /** When they became friends (UC-02-0007). */
  since: IsoDateTime;
};

export type FriendRequest = {
  id: string;
  user: UserBrief;
  createdAt: IsoDateTime;
};

export type FriendRequests = {
  sent: FriendRequest[];
  received: FriendRequest[];
};

/** Relation between the current user and a search result (UC-02-0004 step 3). */
export type Relation =
  | 'none'
  | 'self'
  | 'friend'
  | 'request_sent'
  | 'request_received';

/**
 * Search results show only the display name and avatar (UC-02-0004), never
 * email or profile fields.
 */
export type UserSearchResult = {
  /** Full email for friends; masked ("ho•••@gmail.com") for anyone else. */
  email: string;
  user: UserBrief;
  relation: Relation;
  /** The pending request, when there is one. */
  requestId?: string;
};
