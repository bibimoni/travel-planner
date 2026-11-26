'use client';

import type { TripSummary } from '@/modules/trips/types';

import Link from 'next/link';
import { ArrowRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { LiveDot } from '@/shared/components/LiveDot';
import { stripRefs } from '@/shared/components/RichText';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { daysFromToday, formatDateRange } from '@/shared/lib/format';

import { TripCover } from './TripCover';
import { tripStatus } from './tripStatus';

/** Colour per trip state: going = kinetic, planning = brand, upcoming = teal, ended = grey. */
export const STATE_STYLE: Record<
  TripSummary['status'],
  { bar: string; dot: string; chip: string }
> = {
  ongoing: {
    bar: 'bg-kinetic',
    dot: 'bg-kinetic',
    chip: 'bg-kinetic text-white',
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
      className='hover-lift group block h-full overflow-hidden rounded-xl border border-border/60 bg-card shadow-card'
    >
      <div className='relative aspect-[16/10] overflow-hidden bg-secondary'>
        <div className='lift-zoom absolute inset-0'>
          <TripCover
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
          <span className='absolute right-3 bottom-3 rounded-lg bg-ink/75 px-2.5 py-1 text-sm font-bold text-white backdrop-blur'>
            {cd.label} {cd.value}
            {cd.unit}
          </span>
        )}
      </div>
      <div className='space-y-3 p-4'>
        <div>
          <h3 className='text-lg leading-snug font-bold tracking-[-0.01em] group-hover:text-primary'>
            {t.name}
          </h3>
          <p className='mt-0.5 line-clamp-1 text-sm text-muted-foreground'>
            {t.lastMessage
              ? `${t.lastMessage.authorName}: ${stripRefs(t.lastMessage.text)}`
              : t.startDate
                ? formatDateRange(t.startDate, t.endDate)
                : 'Chưa chọn ngày'}
          </p>
        </div>
        {t.status === 'planning' && (
          <div>
            <div className='mb-1 flex justify-between text-xs'>
              <span className='font-semibold'>
                {t.confirmedCount}/{t.members.length} đã khai báo
              </span>
              {t.myDeclaration !== 'confirmed' && (
                <span className='font-bold text-kinetic-text'>Chờ bạn</span>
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
        <div className='flex items-center justify-between'>
          <AvatarStack max={5} size='sm' users={t.members} />
          <span className='flex items-center gap-1 text-sm font-semibold text-primary opacity-0 transition-opacity group-hover:opacity-100'>
            Mở <ArrowRightIcon className='size-4' />
          </span>
        </div>
      </div>
    </Link>
  );
}
