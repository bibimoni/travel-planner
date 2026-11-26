import type { ReferenceTripCard } from '@/modules/community/types';

import Link from 'next/link';

import { cn } from '@/shared/lib/utils';
import { formatVnd } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { TripCover } from '@/modules/trips/components/TripCover';

/** Photo heights vary so the masonry grid has rhythm. */
const ASPECTS = [
  'aspect-[4/5]',
  'aspect-[4/3]',
  'aspect-[1/1]',
  'aspect-[3/2]',
];

/** One public reference trip (UC-09-0004): photo, route, cost, author. */
export function ReferenceCard({
  trip: r,
  index = 0,
}: {
  index?: number;
  trip: ReferenceTripCard;
}) {
  return (
    <Link
      href={ROUTES.REFERENCE_TRIP(r.id)}
      className='hover-lift group block overflow-hidden rounded-xl border border-border/60 bg-card shadow-card'
    >
      <div
        className={cn(
          'relative overflow-hidden bg-secondary',
          ASPECTS[index % ASPECTS.length]
        )}
      >
        <div className='lift-zoom absolute inset-0'>
          <TripCover
            name={r.title}
            src={r.coverUrl}
            className='text-5xl'
            sizes='(min-width: 1280px) 22vw, (min-width: 640px) 45vw, 100vw'
          />
        </div>
        <span className='absolute top-3 left-3 rounded-full bg-white/95 px-2.5 py-1 text-xs font-bold text-ink shadow-card'>
          {r.durationLabel}
        </span>
        {r.mine && (
          <span className='absolute top-3 right-3 rounded-full bg-primary px-2.5 py-1 text-xs font-bold text-white'>
            Của bạn
          </span>
        )}
      </div>
      <div className='space-y-1.5 p-4'>
        <h3 className='text-[17px] leading-snug font-bold tracking-[-0.01em] group-hover:text-primary'>
          {r.title}
        </h3>
        {r.route && r.route.length > 0 && (
          <p className='line-clamp-2 text-sm text-muted-foreground'>
            {r.route.join(' → ')}
          </p>
        )}
        <p className='tnum text-sm font-semibold'>
          {r.stopCount} điểm · ~{formatVnd(r.costPerPerson)}/người
        </p>
        {r.author && (
          <p className='flex items-center gap-2 pt-1 text-xs text-muted-foreground'>
            <UserAvatar size='xs' user={r.author} /> bởi {r.author.fullName}
          </p>
        )}
      </div>
    </Link>
  );
}
