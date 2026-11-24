import type { TripSummary } from '@/modules/trips/types';

export type HomeTask = {
  id: string;
  link: string;
  title: string;
  ctaLabel: string;
  description?: null | string;
  kind: 'invitation' | 'declaration';
};

export type NearbyPlace = {
  id: string;
  name: string;
  note: string;
  imageUrl: string;
};

export type HomeFeed = {
  tasks: HomeTask[];
  /** Cities coming soon. */
  comingSoon: string[];
  nearby: NearbyPlace[];
  /** Example sentence chips for quick create. */
  ideaSuggestions: string[];
  /** Next trip to show in the hero card. */
  featured:
    | null
    | (TripSummary & {
        firstStop: null | string;
        weatherNote: null | string;
      });
};
