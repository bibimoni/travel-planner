import type { Vnd, IsoDateTime } from '@/shared/types/domain';
import type { PlacePriority } from '@/modules/declarations/types';

export type PlaceCategory = 'food' | 'cafe' | 'arts' | 'checkin' | 'heritage';

/** How much to trust the data of a place (UC-06-0002 step 2). */
export type Reliability = 'low' | 'high' | 'medium';

export type FieldSource = {
  field: string;
  source: string;
  updatedAt: IsoDateTime;
};

export type Place = {
  /** Entry / typical spend per person; 0 = free. */
  cost: Vnd;
  id: string;
  name: string;
  /** Position on the static map, in percent. */
  mapX: number;
  mapY: number;
  /** Opening hours text, one entry per line. */
  hours: string[];
  address: string;
  imageUrl: string;
  openNow: boolean;
  /** One line under the title in lists, e.g. "Đang mở · đóng lúc 18:00". */
  openLabel: string;
  /** Distance from the user, metres. */
  distanceM: number;
  verified: boolean;
  visitMinutes: number;
  /** A tip shown in a warning box, e.g. when it is crowded. */
  note?: null | string;
  /** Marked discontinued (UC-10-0002): shown with a label, cannot be chosen. */
  discontinued: boolean;
  /** Empty strings mean "no data yet" and are shown as such (NFR-16). */
  phone?: null | string;
  /** Where each field comes from and when it was updated (NFR-15). */
  sources: FieldSource[];
  category: PlaceCategory;
  website?: null | string;
  reliability: Reliability;
  reviewSummary?: null | string;
};

/** A place as seen from one trip (UC-06-0002 alt 2.2 / 5.1). */
export type PlaceInTrip = {
  /** Fit with the group, 0–100. Only trip members see it. */
  fitScore: number;
  /** The user's current choice for this trip, if any. */
  myChoice: null | PlacePriority;
};

export type PlaceDetail = Place & { inTrip?: null | PlaceInTrip };

export type PlaceFilters = {
  q?: string;
  openNow?: boolean;
  /** Max distance in metres. */
  maxDistance?: number;
  categories?: PlaceCategory[];
};

/** One ranked suggestion with the reason it was ranked (UC-06-0001 step 4). */
export type PlaceSuggestion = {
  place: Place;
  fitScore: number;
  reasons: string[];
};

export type PlaceSuggestionResult = {
  /** Data source and time of the catalogue that was ranked (NFR-15). */
  source: string;
  generatedAt: IsoDateTime;
  items: PlaceSuggestion[];
  basis: 'group' | 'personal';
};
