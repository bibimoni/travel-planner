'use client';

import { useState } from 'react';

import { useRouter } from 'next/navigation';
import { PlusIcon, SearchIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { TripCard } from '@/modules/trips/components/TripCard';
import { useTrips } from '@/modules/trips/services/trips.query';
import { PageHero, heroButton } from '@/shared/components/PageHero';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import {
  STATE_FILTERS,
  type StateFilter,
} from '@/modules/trips/components/tripStatus';

/** UC-05-0003: every trip the user is in, with keyword and state filters. */
export function TripsListPage() {
  const [q, setQ] = useState('');
  const [status, setStatus] = useState<StateFilter>('all');
  const router = useRouter();
  const { data, isError, refetch, isPending } = useTrips({
    q: q.trim() || undefined,
    status: status === 'all' ? undefined : status,
  });

  return (
    <div className='pb-16'>
      <PageHero
        eyebrow='Chuyến đi'
        title='Chuyến đi của bạn'
        description='Mỗi chuyến đi có một nhóm, một hội thoại và một sổ chi tiêu riêng.'
        actions={
          <Button
            size='lg'
            className={heroButton}
            onClick={() => router.push(ROUTES.TRIPS.NEW)}
          >
            <PlusIcon /> Tạo chuyến đi
          </Button>
        }
      >
        <div className='flex flex-wrap items-center gap-3 rounded-xl bg-card p-3 shadow-panel'>
          <div className='relative min-w-0 flex-1'>
            <SearchIcon className='absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle-foreground' />
            <input
              value={q}
              aria-label='Tìm chuyến đi'
              placeholder='Tìm theo tên chuyến đi'
              onChange={e => setQ(e.target.value)}
              className='h-11 w-full rounded-md border border-input bg-background pr-3 pl-9 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
            />
          </div>
          <ToggleGroup
            type='single'
            value={status}
            aria-label='Lọc theo trạng thái'
            className='flex-wrap rounded-md bg-secondary p-0.5'
            onValueChange={v => v && setStatus(v as StateFilter)}
          >
            {STATE_FILTERS.map(f => (
              <ToggleGroupItem
                key={f.value}
                value={f.value}
                className='h-10 px-4 text-sm'
              >
                {f.label}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </div>
      </PageHero>

      <div className='mx-auto mt-8 w-full max-w-[1320px] px-4 md:px-8'>
        {isPending ? (
          <div className='grid gap-5 sm:grid-cols-2 xl:grid-cols-3'>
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
        ) : data.items.length === 0 ? (
          <EmptyState
            title={
              q || status !== 'all'
                ? 'Không có chuyến đi nào khớp'
                : 'Bạn chưa có chuyến đi nào'
            }
            action={
              !q && status === 'all' ? (
                <Button onClick={() => router.push(ROUTES.TRIPS.NEW)}>
                  <PlusIcon /> Tạo chuyến đi
                </Button>
              ) : undefined
            }
          />
        ) : (
          <div className='grid gap-5 sm:grid-cols-2 xl:grid-cols-3'>
            {data.items.map((t, i) => (
              <Reveal key={t.id} index={i % 3}>
                <TripCard trip={t} />
              </Reveal>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
