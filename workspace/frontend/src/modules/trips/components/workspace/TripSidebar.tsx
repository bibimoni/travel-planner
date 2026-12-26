'use client';

import { useState } from 'react';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import {
  PlusIcon,
  SearchIcon,
  PanelLeftOpenIcon,
  PanelLeftCloseIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { formatShortTimestamp } from '@/shared/lib/format';
import { useTrips } from '@/modules/trips/services/trips.query';
import { TripCover } from '@/modules/trips/components/TripCover';
import {
  tripStatus,
  STATE_FILTERS,
  type StateFilter,
} from '@/modules/trips/components/tripStatus';
import {
  Select,
  SelectItem,
  SelectValue,
  SelectTrigger,
  SelectContent,
} from '@/shared/components/ui/select';

/**
 * Left list of the trip screen (frames p2-00 / p2-10): create, search, filter
 * by state (UC-05-0003). Collapses to a rail of trip thumbnails.
 */
export function TripSidebar({
  activeId,
  onToggle,
  collapsed = false,
}: {
  activeId?: string;
  collapsed?: boolean;
  onToggle?: () => void;
}) {
  const [q, setQ] = useState('');
  const [status, setStatus] = useState<StateFilter>('all');
  const router = useRouter();
  const { data, isError, refetch, isPending } = useTrips({
    q: q.trim() || undefined,
    status: status === 'all' ? undefined : status,
  });

  if (collapsed) {
    return (
      <div className='flex h-full min-h-0 flex-col items-center gap-2 py-3'>
        <Button
          size='icon-sm'
          variant='ghost'
          onClick={onToggle}
          aria-label='Mở rộng danh sách chuyến đi'
        >
          <PanelLeftOpenIcon />
        </Button>
        <Button
          size='icon'
          aria-label='Tạo chuyến đi'
          onClick={() => router.push(ROUTES.TRIPS.NEW)}
        >
          <PlusIcon />
        </Button>
        <ul className='mt-1 min-h-0 flex-1 space-y-2 overflow-y-auto px-1'>
          {data?.items.map(t => (
            <li key={t.id}>
              <Link
                title={t.name}
                aria-label={t.name}
                href={ROUTES.TRIPS.DETAIL(t.id)}
                aria-current={t.id === activeId ? 'page' : undefined}
                className={cn(
                  'relative block size-10 overflow-hidden rounded-md ring-offset-2 transition',
                  t.id === activeId ? 'ring-2 ring-primary' : 'hover:opacity-80'
                )}
              >
                <TripCover
                  sizes='40px'
                  tripId={t.id}
                  name={t.name}
                  src={t.coverUrl}
                />
                {t.hasUnread && (
                  <span className='absolute top-0.5 right-0.5 size-2 rounded-full bg-kinetic ring-2 ring-card' />
                )}
              </Link>
            </li>
          ))}
        </ul>
      </div>
    );
  }

  return (
    <div className='flex h-full min-h-0 flex-col'>
      <div className='space-y-2 p-3'>
        <div className='flex items-center justify-between'>
          <h2 className='text-sm font-bold'>Chuyến đi của bạn</h2>
          {onToggle && (
            <Button
              size='icon-sm'
              variant='ghost'
              onClick={onToggle}
              aria-label='Thu gọn danh sách chuyến đi'
            >
              <PanelLeftCloseIcon />
            </Button>
          )}
        </div>
        <Button
          className='w-full'
          onClick={() => router.push(ROUTES.TRIPS.NEW)}
        >
          <PlusIcon /> Tạo chuyến đi
        </Button>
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
        </div>
        <Select value={status} onValueChange={v => setStatus(v as StateFilter)}>
          <SelectTrigger className='w-full' aria-label='Lọc theo trạng thái'>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {STATE_FILTERS.map(f => (
              <SelectItem key={f.value} value={f.value}>
                {f.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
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
                    <TripCover
                      sizes='44px'
                      tripId={t.id}
                      name={t.name}
                      src={t.coverUrl}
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
                        {tripStatus(t).label} · {t.members.length} người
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
    </div>
  );
}
