'use client';

import type { TripSummary } from '@/modules/trips/types';

import Link from 'next/link';
import { CalendarIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Badge } from '@/shared/components/ui/badge';
import { LiveDot } from '@/shared/components/LiveDot';
import { stripRefs } from '@/shared/components/RichText';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { daysFromToday, formatDateRange } from '@/shared/lib/format';

import { TripCover } from './TripCover';
import { datesPassed } from './tripList';
import { tripStatus } from './tripStatus';

/** Colour per trip state: going = kinetic, planning = brand, upcoming = teal, ended = grey. */
export const STATE_STYLE: Record<
  TripSummary['status'],
  { bar: string; dot: string; chip: string }
> = {
  ongoing: {
    bar: 'bg-kinetic',
    dot: 'bg-kinetic',
    chip: 'bg-kinetic-hover text-white',
  },
  planning: {
    bar: 'bg-primary',
    dot: 'bg-primary',
    chip: 'bg-primary-tint text-primary-hover',
  },
  not_started: {
    dot: 'bg-[#0F766E]',
    bar: 'bg-[#0F766E]',
    chip: 'bg-[#CCFBF1] text-[#0F766E]',
  },
  ended: {
    dot: 'bg-subtle-foreground',
    bar: 'bg-subtle-foreground',
    chip: 'bg-secondary text-muted-foreground',
  },
};

/** "Ngày 2/4" while travelling, "Còn 5 ngày" before, null otherwise. */
export const countdown = (t: TripSummary) => {
  if (!t.startDate) return null;
  const until = daysFromToday(t.startDate);
  if (t.status === 'ongoing') {
    const total = t.endDate ? daysFromToday(t.endDate) - until + 1 : 1;
    return {
      label: 'Ngày',
      unit: `/${total}`,
      value: Math.min(total, 1 - until),
    };
  }
  if (until > 0) return { value: until, label: 'Còn', unit: ' ngày' };
  return null;
};

/** Trip card: photo zooms on hover, state colour, declaration progress, group. */
export function TripCard({ trip: t }: { trip: TripSummary }) {
  const s = STATE_STYLE[t.status];
  const status = tripStatus(t);
  const pct = t.members.length
    ? Math.round((t.confirmedCount / t.members.length) * 100)
    : 0;
  const cd = countdown(t);

  return (
    <Link
      href={ROUTES.TRIPS.DETAIL(t.id)}
      className='hover-lift group flex h-full flex-col overflow-hidden rounded-xl border border-border/60 bg-card shadow-card outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2'
    >
      <div className='relative aspect-[2/1] shrink-0 overflow-hidden bg-secondary'>
        <div className='lift-zoom absolute inset-0'>
          <TripCover
            tripId={t.id}
            name={t.name}
            src={t.coverUrl}
            className='text-5xl'
            sizes='(min-width: 1280px) 33vw, 50vw'
          />
        </div>
        <span className='absolute inset-0 bg-[linear-gradient(180deg,rgba(8,22,40,0.35)_0%,transparent_40%)]' />
        <span
          className={cn(
            'absolute top-3 left-3 inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-bold',
            s.chip
          )}
        >
          {t.status === 'ongoing' && <LiveDot className='bg-white' />}
          {t.archived ? 'Đã lưu trữ' : status.label.split(' · ')[0]}
        </span>
        {t.hasUnread && (
          <span className='absolute top-3 right-3 rounded-full bg-white px-2.5 py-1 text-xs font-bold text-kinetic-text shadow-card'>
            Tin mới
          </span>
        )}
        {cd && (
          <span className='absolute right-3 bottom-3 rounded-lg tnum bg-ink/85 px-2.5 py-1 text-sm font-bold text-white'>
            {cd.label} {cd.value}
            {cd.unit}
          </span>
        )}
      </div>
      <div className='flex flex-1 flex-col gap-3 p-4'>
        <div>
          <h3 className='line-clamp-2 text-lg leading-snug font-bold tracking-[-0.01em] group-hover:text-primary'>
            {t.name}
          </h3>
          <p className='tnum mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground'>
            <CalendarIcon className='size-4 shrink-0' />
            {formatDateRange(t.startDate, t.endDate)}
            {datesPassed(t) && <Badge variant='warning'>Ngày đi đã qua</Badge>}
          </p>
          {t.lastMessage && (
            <p className='mt-1 line-clamp-1 text-sm text-muted-foreground'>
              {t.lastMessage.authorName}: {stripRefs(t.lastMessage.text)}
            </p>
          )}
        </div>
        {t.status === 'planning' && !t.archived && (
          <div>
            <div className='mb-1.5 flex flex-wrap justify-between gap-x-3 text-xs'>
              <span className='tnum font-semibold'>
                {t.confirmedCount}/{t.members.length} đã khai báo
              </span>
              {t.myDeclaration !== 'confirmed' && (
                <span className='font-bold text-kinetic-text'>
                  {t.myDeclaration === 'draft'
                    ? 'Bạn còn bản nháp'
                    : 'Bạn chưa khai báo'}
                </span>
              )}
            </div>
            <div className='h-1.5 overflow-hidden rounded-full bg-secondary'>
              <div
                style={{ width: `${pct}%` }}
                className={cn('h-full animate-grow-x rounded-full', s.bar)}
              />
            </div>
          </div>
        )}
        <div className='mt-auto flex items-center justify-between gap-3 text-sm text-muted-foreground'>
          <AvatarStack max={5} size='sm' users={t.members} />
          <span className='tnum'>{t.members.length} người</span>
        </div>
      </div>
    </Link>
  );
}
