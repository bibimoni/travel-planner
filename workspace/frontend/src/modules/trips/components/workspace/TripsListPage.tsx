'use client';

import type { TripSummary } from '@/modules/trips/types';

import { useState } from 'react';

import Link from 'next/link';
import { XIcon, PlusIcon, SearchIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { TripRow } from '@/modules/trips/components/TripRow';
import { TripCard } from '@/modules/trips/components/TripCard';
import { useTrips } from '@/modules/trips/services/trips.query';
import { PageHero, heroButton } from '@/shared/components/PageHero';
import { useDebouncedValue } from '@/shared/hooks/useDebouncedValue';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import {
  STATE_FILTERS,
  type StateFilter,
} from '@/modules/trips/components/tripStatus';
import {
  groupTrips,
  countByState,
  matchesState,
} from '@/modules/trips/components/tripList';
import {
  Select,
  SelectItem,
  SelectValue,
  SelectTrigger,
  SelectContent,
} from '@/shared/components/ui/select';

const GRID = 'grid gap-5 sm:grid-cols-2 xl:grid-cols-3';

/** UC-05-0003: every trip the user is in, with keyword and state filters. */
export function TripsListPage() {
  const [q, setQ] = useState('');
  const [status, setStatus] = useState<StateFilter>('all');
  const keyword = useDebouncedValue(q.trim());
  // The state filter works on the loaded list: it answers at once and can show counts.
  const { data, isError, refetch, isPending, isPlaceholderData } = useTrips({
    q: keyword || undefined,
  });
  const counts = data && countByState(data.items);
  const shown = data?.items.filter(t => matchesState(t, status)) ?? [];
  const filtered = !!q || status !== 'all';
  const clear = () => {
    setQ('');
    setStatus('all');
  };

  return (
    <div className='pb-16'>
      <PageHero
        title='Chuyến đi của bạn'
        image='/images/places/sa-pa.jpg'
        description='Mỗi chuyến đi có một nhóm, một hội thoại và một sổ chi tiêu riêng.'
        actions={
          <Button asChild size='lg' className={heroButton}>
            <Link href={ROUTES.TRIPS.NEW}>
              <PlusIcon /> Tạo chuyến đi
            </Link>
          </Button>
        }
      >
        <div className='flex flex-col gap-3 rounded-xl bg-card p-3 shadow-panel sm:flex-row sm:items-center'>
          <div className='relative min-w-0 flex-1'>
            <SearchIcon className='absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle-foreground' />
            <input
              value={q}
              aria-label='Tìm chuyến đi'
              placeholder='Tìm theo tên chuyến đi'
              onChange={e => setQ(e.target.value)}
              className='h-11 w-full rounded-md border border-input bg-background pr-11 pl-9 text-base outline-none placeholder:text-subtle-foreground focus-visible:border-primary focus-visible:ring-1 focus-visible:ring-primary sm:text-sm'
            />
            {q && (
              <button
                type='button'
                aria-label='Xóa từ khóa'
                onClick={() => setQ('')}
                className='absolute top-0 right-0 grid size-11 place-items-center rounded-md text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-inset'
              >
                <XIcon className='size-4' />
              </button>
            )}
          </div>
          <Select
            value={status}
            onValueChange={v => setStatus(v as StateFilter)}
          >
            <SelectTrigger
              aria-label='Lọc theo trạng thái'
              className='w-full data-[size=default]:h-11 sm:w-56 lg:hidden'
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {STATE_FILTERS.map(f => (
                <SelectItem key={f.value} value={f.value} className='min-h-11'>
                  {f.label}
                  {counts && ` (${counts[f.value]})`}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <ToggleGroup
            type='single'
            value={status}
            aria-label='Lọc theo trạng thái'
            onValueChange={v => v && setStatus(v as StateFilter)}
            className='hidden rounded-md bg-secondary p-0.5 lg:flex'
          >
            {STATE_FILTERS.map(f => (
              <ToggleGroupItem
                key={f.value}
                value={f.value}
                className='h-10 gap-1.5 rounded-md! px-3.5 text-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-primary data-[state=on]:bg-card data-[state=on]:font-semibold data-[state=on]:text-primary data-[state=on]:shadow-card!'
              >
                {f.label}
                {counts && (
                  <span className='tnum text-xs font-semibold'>
                    {counts[f.value]}
                  </span>
                )}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </div>
      </PageHero>

      <div className='mx-auto mt-8 w-full max-w-[1320px] px-4 md:px-8'>
        <p role='status' className='sr-only'>
          {isPending
            ? 'Đang tải chuyến đi'
            : data && filtered && `Có ${shown.length} chuyến đi phù hợp`}
        </p>
        {isPending ? (
          <div className={GRID}>
            {[0, 1, 2].map(i => (
              <Skeleton key={i} className='h-80 rounded-xl' />
            ))}
          </div>
        ) : isError ? (
          <EmptyState
            title='Chưa tải được chuyến đi'
            action={
              <Button variant='outline' onClick={() => refetch()}>
                Tải lại
              </Button>
            }
          />
        ) : shown.length > 0 ? (
          <div
            aria-busy={isPlaceholderData}
            className={cn(
              'transition-opacity duration-200',
              isPlaceholderData && 'opacity-60'
            )}
          >
            <TripGroups trips={shown} />
          </div>
        ) : filtered ? (
          <EmptyState
            title='Không có chuyến đi nào khớp'
            action={
              <Button onClick={clear} variant='outline'>
                Xem tất cả chuyến đi
              </Button>
            }
          />
        ) : (
          <EmptyState
            title='Bạn chưa có chuyến đi nào'
            description='Tạo chuyến đi, mời bạn bè rồi cùng khai báo yêu cầu để nhận gợi ý lịch trình.'
            action={
              <Button asChild>
                <Link href={ROUTES.TRIPS.NEW}>
                  <PlusIcon /> Tạo chuyến đi
                </Link>
              </Button>
            }
          />
        )}
      </div>
    </div>
  );
}

/** Open trips as cards, ended ones as a compact list below. */
function TripGroups({ trips }: { trips: TripSummary[] }) {
  const { open, over } = groupTrips(trips);
  return (
    <div className='space-y-12'>
      {open.length > 0 && (
        <section aria-labelledby='open-trips'>
          <h2 id='open-trips' className='mb-4 text-xl font-bold'>
            Hiện tại và sắp tới
          </h2>
          <ul className={GRID}>
            {open.map(t => (
              <li key={t.id}>
                <TripCard trip={t} />
              </li>
            ))}
          </ul>
        </section>
      )}
      {over.length > 0 && (
        <section aria-labelledby='over-trips'>
          <h2 id='over-trips' className='mb-4 text-xl font-bold'>
            Đã kết thúc
          </h2>
          <ul className='divide-y overflow-hidden rounded-xl border bg-card'>
            {over.map(t => (
              <li key={t.id}>
                <TripRow trip={t} />
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
