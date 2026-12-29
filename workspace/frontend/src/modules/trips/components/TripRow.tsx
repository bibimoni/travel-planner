import type { TripSummary } from '@/modules/trips/types';

import Link from 'next/link';

import { ROUTES } from '@/shared/constants/routes';
import { formatDateRange } from '@/shared/lib/format';
import { AvatarStack } from '@/shared/components/UserAvatar';

import { TripCover } from './TripCover';

/** One ended or archived trip: a compact row, so open trips keep the attention. */
export function TripRow({ trip: t }: { trip: TripSummary }) {
  return (
    <Link
      href={ROUTES.TRIPS.DETAIL(t.id)}
      className='group flex items-center gap-4 px-4 py-3 transition-colors outline-none hover:bg-primary-tint-soft focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-inset'
    >
      <span className='relative size-12 shrink-0 overflow-hidden rounded-md'>
        <TripCover sizes='48px' tripId={t.id} name={t.name} src={t.coverUrl} />
      </span>
      <span className='min-w-0 flex-1'>
        <span className='flex items-center gap-2'>
          <strong className='truncate font-semibold group-hover:text-primary'>
            {t.name}
          </strong>
          {t.hasUnread && (
            <span className='shrink-0 text-xs font-bold text-kinetic-text'>
              Tin mới
            </span>
          )}
        </span>
        <span className='tnum block text-sm text-muted-foreground'>
          {formatDateRange(t.startDate, t.endDate)}
          {t.archived && ' · Đã lưu trữ'}
        </span>
      </span>
      <span className='flex shrink-0 items-center gap-3 text-sm text-muted-foreground'>
        <AvatarStack
          max={4}
          size='sm'
          users={t.members}
          className='hidden sm:flex'
        />
        <span className='tnum min-w-16 text-right'>
          {t.members.length} người
        </span>
      </span>
    </Link>
  );
}
