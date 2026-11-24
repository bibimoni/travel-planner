import type { Vnd, IsoDate, UserBrief } from '@/shared/types/domain';

/** A phương án kept in the trip (UC-07-0002). */
export type KeptPlan = {
  id: string;
  /** "A", "B"… */
  label: string;
  title: string;
  /** 0–100, how well the plan fits the group's declarations. */
  fitScore: number;
  dayCount: number;
  keptBy: UserBrief;
  stopCount: number;
  walkingKm: number;
  costPerPerson: Vnd;
};

export type ItineraryStop = {
  id: string;
  time: string;
  order: number;
  /** Map position in percent of the static map, until a map lib is chosen. */
  mapX?: number;
  mapY?: number;
  detail: string;
  placeName: string;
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
