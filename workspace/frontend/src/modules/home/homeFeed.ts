import type { TripSummary } from '@/modules/trips/types';
import type { Invitation } from '@/modules/invitations/types';
import type { HomeTask, HomeFeed } from '@/modules/home/types';

import { ROUTES } from '@/shared/constants/routes';
import { datesPassed } from '@/modules/trips/components/tripList';

/**
 * Gin has no home feed, so the next trip and the waiting tasks come from the
 * caller's own trips and invitations.
 */
export const homeFocus = (
  trips: TripSummary[],
  invitations: Invitation[]
): Pick<HomeFeed, 'tasks' | 'featured'> => {
  const active = trips
    .filter(t => !t.archived && t.status !== 'ended')
    // Ongoing first, then by start date; no date, then dates already past, go last.
    .sort(
      (a, b) =>
        Number(b.status === 'ongoing') - Number(a.status === 'ongoing') ||
        Number(datesPassed(a)) - Number(datesPassed(b)) ||
        (a.startDate ?? '9999').localeCompare(b.startDate ?? '9999')
    );
  const tasks: HomeTask[] = [
    ...invitations.map(i => ({
      id: i.id,
      ctaLabel: 'Xem lời mời',
      link: ROUTES.INVITATIONS,
      kind: 'invitation' as const,
      title: `Trả lời lời mời vào “${i.trip.name}”`,
      description: `${i.inviter.fullName} mời bạn tham gia.`,
    })),
    ...active
      .filter(t => t.myDeclaration !== 'confirmed')
      .map(t => ({
        id: t.id,
        ctaLabel: 'Khai báo',
        kind: 'declaration' as const,
        title: `Khai báo cho ${t.name}`,
        link: ROUTES.TRIPS.TAB(t.id, 'declare'),
      })),
  ];
  return {
    tasks,
    featured: active[0]
      ? { ...active[0], firstStop: null, weatherNote: null }
      : null,
  };
};
