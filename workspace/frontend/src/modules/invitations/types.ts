import type { IsoDate, UserBrief, IsoDateTime } from '@/shared/types/domain';

/** An invitation to join a trip, seen by the invitee. */
export type Invitation = {
  id: string;
  inviter: UserBrief;
  createdAt: IsoDateTime;
  joinedMembers: UserBrief[];
  trip: {
    id: string;
    name: string;
    location: string;
    coverUrl: null | string;
    endDate: null | IsoDate;
    startDate: null | IsoDate;
    /** e.g. "Tối thứ 7" when the trip has no full dates. */
    timeLabel?: null | string;
  };
};

/** Public preview of an invite link (no sign-in needed). */
export type InviteLinkPreview = Omit<Invitation, 'id' | 'createdAt'> & {
  code: string;
  expired: boolean;
  alreadyMember?: boolean;
};
