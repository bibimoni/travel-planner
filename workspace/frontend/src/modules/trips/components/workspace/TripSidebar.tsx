'use client';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { PlusIcon, SearchIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { stripRefs } from '@/shared/components/RichText';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { formatShortTimestamp } from '@/shared/lib/format';
import { useTrips } from '@/modules/trips/services/trips.query';
import { tripStatus } from '@/modules/trips/components/tripStatus';
import { CreateTripDialog } from '@/modules/trips/components/CreateTripDialog';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';

/** Left list of the trip screen: search, filter by state (UC-05-0003), create. */
export function TripSidebar({ activeId }: { activeId?: string }) {
  const [q, setQ] = useState('');
  const [status, setStatus] = useState<'ended' | 'active'>('active');
  const [creating, setCreating] = useState(false);
  const { data, isError, refetch, isPending } = useTrips({
    status,
    q: q.trim() || undefined,
  });

  return (
    <div className='flex h-full min-h-0 flex-col'>
      <div className='space-y-2 p-3'>
        <div className='flex gap-2'>
          <div className='relative flex-1'>
            <SearchIcon className='absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-subtle-foreground' />
            <input
              value={q}
              aria-label='Tìm chuyến đi'
              placeholder='Tìm chuyến đi'
              onChange={e => setQ(e.target.value)}
              className='h-10 w-full rounded-md border border-input bg-background pr-3 pl-8 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
            />
          </div>
          <Button
            size='icon'
            aria-label='Tạo chuyến đi'
            onClick={() => setCreating(true)}
          >
            <PlusIcon />
          </Button>
        </div>
        <ToggleGroup
          type='single'
          value={status}
          className='w-full rounded-md bg-secondary p-0.5'
          onValueChange={v => v && setStatus(v as 'ended' | 'active')}
        >
          <ToggleGroupItem value='active' className='h-7 flex-1 text-xs'>
            Đang hoạt động
          </ToggleGroupItem>
          <ToggleGroupItem value='ended' className='h-7 flex-1 text-xs'>
            Đã kết thúc
          </ToggleGroupItem>
        </ToggleGroup>
      </div>

      <nav
        aria-label='Chuyến đi'
        className='min-h-0 flex-1 overflow-y-auto px-2 pb-3'
      >
        {isPending ? (
          <div className='space-y-2 p-1'>
            {[0, 1, 2].map(i => (
              <Skeleton key={i} className='h-16' />
            ))}
          </div>
        ) : isError ? (
          <p className='p-3 text-sm'>
            Chưa tải được.{' '}
            <button
              onClick={() => refetch()}
              className='font-bold text-primary underline'
            >
              Tải lại
            </button>
          </p>
        ) : data.items.length === 0 ? (
          <p className='p-3 text-center text-sm text-muted-foreground'>
            {q ? 'Không có chuyến đi nào khớp.' : 'Chưa có chuyến đi nào.'}
          </p>
        ) : (
          <ul className='space-y-1'>
            {data.items.map(t => (
              <li key={t.id}>
                <Link
                  href={ROUTES.TRIPS.DETAIL(t.id)}
                  aria-current={t.id === activeId ? 'page' : undefined}
                  className={cn(
                    'flex items-center gap-3 rounded-lg p-2 transition-colors',
                    t.id === activeId
                      ? 'bg-primary-tint-soft'
                      : 'hover:bg-secondary'
                  )}
                >
                  <span className='relative size-11 shrink-0 overflow-hidden rounded-md'>
                    <Image
                      fill
                      alt=''
                      sizes='44px'
                      src={t.coverUrl}
                      className='object-cover'
                    />
                  </span>
                  <span className='min-w-0 flex-1'>
                    <span className='flex items-baseline justify-between gap-2'>
                      <strong className='truncate text-sm'>{t.name}</strong>
                      <span className='tnum shrink-0 text-[11px] text-muted-foreground'>
                        {formatShortTimestamp(t.lastActivityAt)}
                      </span>
                    </span>
                    <span
                      className={cn(
                        'flex items-center gap-1.5 text-xs',
                        t.hasUnread
                          ? 'font-semibold text-foreground'
                          : 'text-muted-foreground'
                      )}
                    >
                      <span className='truncate'>
                        {t.lastMessage
                          ? `${t.lastMessage.authorName}: ${stripRefs(t.lastMessage.text)}`
                          : tripStatus(t).label}
                      </span>
                      {t.hasUnread && (
                        <span
                          aria-label='Có tin mới'
                          className='ml-auto size-2 shrink-0 rounded-full bg-kinetic'
                        />
                      )}
                    </span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </nav>
      <CreateTripDialog open={creating} onOpenChange={setCreating} />
    </div>
  );
}
