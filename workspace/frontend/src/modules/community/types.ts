import type { PlaceCategory } from '@/modules/places/types';
import type { Vnd, UserBrief, IsoDateTime } from '@/shared/types/domain';

export type Theme = 'food' | 'slow' | 'night' | 'nature' | 'heritage';
export type DurationKey = 'one' | 'half' | 'multi';

/** A reference trip in the public list (UC-09-0004). Never carries members, messages or requests (FR-68). */
export type ReferenceTripCard = {
  id: string;
  title: string;
  /** The current user published it and can take it down (UC-09-0003). */
  mine?: boolean;
  themes?: Theme[];
  /** Main places in order, "A → B → C". */
  route?: string[];
  stopCount: number;
  dayCount?: number;
  location?: string;
  costPerPerson: Vnd;
  /** "1 ngày", "Buổi tối"… */
  durationLabel: string;
  duration?: DurationKey;
  coverUrl: null | string;
  walkingKm?: null | number;
  /** Who published it (shown as "bởi …"). */
  author?: null | UserBrief;
  description?: null | string;
};

export type ReferenceStop = {
  id: string;
  time: string;
  name: string;
  detail: string;
  /** Data missing or not verified (NFR-16). */
  unverified?: boolean;
  /** Linked catalogue place, when there is one (opens UC-06-0002). */
  placeId?: null | string;
  imageUrl?: null | string;
};

export type ReferenceTripDetail = ReferenceTripCard & {
  publishedAt: IsoDateTime;
  days: { label: string; stops: ReferenceStop[] }[];
};

export type ReferenceFilters = {
  q?: string;
  /** Any of these themes. */
  themes?: Theme[];
  /** Trips that include every one of these places. */
  places?: string[];
  /** Destination, e.g. "Hà Nội", "Đà Lạt". */
  location?: string;
  duration?: DurationKey;
};

/** A trip of mine that can be published (UC-09-0002): finalized, no public reference yet. */
export type PublishableTrip = {
  name: string;
  tripId: string;
  status: string;
  dayCount: number;
  coverUrl: null | string;
  /** An existing public reference of this trip, if any (exception at step 2). */
  publicId?: null | string;
  stops: { day: number; time: string; name: string }[];
};

export type ProposalStatus = 'pending' | 'approved' | 'rejected' | 'needs_info';

/** UC-09-0001: a place suggested to HarmoTrek, reviewed by a Business Admin (UC-10-0003). */
export type PlaceProposal = {
  id: string;
  name: string;
  mapX: number;
  mapY: number;
  cost: string;
  note: string;
  hours: string;
  source: string;
  address: string;
  photoUrl: string;
  status: ProposalStatus;
  /** Why it needs more info or was rejected. */
  reason?: null | string;
  createdAt: IsoDateTime;
  category: PlaceCategory;
};

export type ProposalInput = Omit<
  PlaceProposal,
  'id' | 'status' | 'reason' | 'createdAt'
>;
