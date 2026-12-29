import type { LeafletLeg } from '@/shared/components/LeafletMap';
import type { Vnd, IsoDate, UserBrief } from '@/shared/types/domain';

/** A phương án kept in the trip (UC-07-0002). */
export type KeptPlan = {
  id: string;
  /** "A", "B"…; empty for a plan from Gin, which goes by its title. */
  label: string;
  title: string;
  dayCount: number;
  /** 0–100, how well the plan fits the group's declarations; Gin does not compute it. */
  fitScore?: number;
  keptBy: UserBrief;
  stopCount: number;
  /** Soft-deleted (UC-07-0003): hidden from lists, references show "không còn". */
  deleted?: boolean;
  walkingKm?: number;
  costPerPerson: Vnd;
  /** This plan is the trip's effective itinerary (UC-07-0006). */
  finalized?: boolean;
  /** Total walking time and travel time, minutes (compare screen). */
  travelMinutes?: number;
};

export type ItineraryStop = {
  id: string;
  cost?: Vnd;
  /** Real position and day number, from Gin only. */
  lat?: number;
  lon?: number;
  day?: number;
  time: string;
  order: number;
  /** Map position in percent of the static map, until a map lib is chosen. */
  mapX?: number;
  mapY?: number;
  detail: string;
  placeId?: string;
  placeName: string;
  /** Leaving time and estimated spend at this stop (UC-07-0004 step 4). */
  leaveTime?: string;
  /** Contact of the place, for "Gọi điện" while travelling (UC-08-0001). */
  phone?: null | string;
  imageUrl?: null | string;
};

export type ItineraryDay = {
  date: IsoDate;
  stops: ItineraryStop[];
};

export type PlanItinerary = {
  plan: KeptPlan;
  days: ItineraryDay[];
};

/** How well a plan serves each member, within what they chose to share (UC-07-0004 step 2). */
export type MemberFit = {
  user: UserBrief;
  /** null when the member has no confirmed declaration yet. */
  score: null | number;
  note?: null | string;
};

export type PlanDetail = PlanItinerary & {
  totalCost: Vnd;
  memberFit: MemberFit[];
  /** Places that are discontinued now (UC-07-0006: the plan no longer validates). */
  invalidPlaces: string[];
};

/** A plan HarmoTrek proposed for one person, before it is kept (UC-07-0001). */
export type PlanSuggestion = {
  id: string;
  title: string;
  /** Already kept by this user (UC-07-0002 exception: no duplicates). */
  kept?: boolean;
  fitScore: number;
  dayCount: number;
  stopCount: number;
  walkingKm: number;
  costPerPerson: Vnd;
};

export type SuggestionParams = {
  dates: IsoDate[];
  /** Lines of shared values only (NFR-04). */
  lines: { label: string; value: string }[];
  /** Members counted and their declaration state. */
  members: { user: UserBrief; status: 'none' | 'draft' | 'confirmed' }[];
};

export type SuggestionResult = {
  /** Why nothing could be planned, when `suggestions` is empty. */
  explanation?: null | string;
  suggestions: PlanSuggestion[];
};

/** The roads of a phương án, one list of chặng per day. */
export type PlanPaths = {
  planId: string;
  days: {
    day: number;
    legs: (LeafletLeg & {
      mode?: string;
      toPlaceId: string;
      fromPlaceId: string;
    })[];
  }[];
};
