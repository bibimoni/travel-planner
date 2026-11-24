import type { Vnd } from '@/shared/types/domain';

export type ReferenceTripCard = {
  id: string;
  title: string;
  coverUrl: string;
  stopCount: number;
  costPerPerson: Vnd;
  /** "1 ngày", "Buổi tối"… */
  durationLabel: string;
  walkingKm?: null | number;
};
