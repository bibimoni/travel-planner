import type { WalkingRange } from '@/modules/preferences/types';
import type {
  Vnd,
  IsoDate,
  UserBrief,
  IsoDateTime,
  DeclarationStatus,
} from '@/shared/types/domain';

export type PlacePriority = 'required' | 'preferred';

export type DeclaredPlace = {
  name: string;
  placeId: string;
  priority: PlacePriority;
};

/** Fields a member can share; everything is private by default (UC-05-0010). */
export type ShareableField =
  | 'places'
  | 'walking'
  | 'freeDates'
  | 'constraints'
  | 'budgetPerDay';

/** Yêu cầu cá nhân of the current user for one trip. */
export type Declaration = {
  note: string;
  freeDates: IsoDate[];
  constraints: string[];
  places: DeclaredPlace[];
  budgetPerDay: Vnd | null;
  status: DeclarationStatus;
  walking: null | WalkingRange;
  confirmedAt?: null | IsoDateTime;
  shared: Record<ShareableField, boolean>;
  /** Where the draft was pre-filled from, for the hint line. */
  prefilledFrom?: { preferences: boolean; commandAt?: null | IsoDateTime };
};

export type DeclarationDraftInput = Omit<
  Declaration,
  'status' | 'confirmedAt' | 'prefilledFrom'
>;

/** What one member sees about another member's declaration. */
export type MemberDeclaration = {
  isMe: boolean;
  user: UserBrief;
  status: DeclarationStatus;
  sharedSummary: null | string;
  privateSummary: null | string;
};

export type TripDeclarationOverview = {
  /** Calendar of the trip, to choose free dates from. */
  tripDates: IsoDate[];
  members: MemberDeclaration[];
};
