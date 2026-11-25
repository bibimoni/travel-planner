'use client';

import { useState } from 'react';

import { PlusIcon, SearchIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { Badge } from '@/shared/components/ui/badge';
import { formatDateRange } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { stripRefs } from '@/shared/components/RichText';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { ContentCard } from '@/shared/components/ContentCard';
import { useTrips } from '@/modules/trips/services/trips.query';
import { CreateTripDialog } from '@/modules/trips/components/CreateTripDialog';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import {
  tripStatus,
  declarationLine,
} from '@/modules/trips/components/tripStatus';

/** UC-05-0003: every trip the user is in, with keyword and state filters. */
export function TripsListPage() {
  const [q, setQ] = useState('');
  const [status, setStatus] = useState<'ended' | 'active'>('active');
  const [creating, setCreating] = useState(false);
  const { data, isError, refetch, isPending } = useTrips({
    status,
    q: q.trim() || undefined,
  });

  return (
    <div className='container-app py-8'>
      <div className='mb-6 flex flex-wrap items-center justify-between gap-3'>
        <h1 className='text-[28px] font-bold tracking-[-0.03em]'>Chuyến đi</h1>
        <div className='flex flex-wrap items-center gap-2'>
          <div className='relative'>
            <SearchIcon className='absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-subtle-foreground' />
            <input
              value={q}
              aria-label='Tìm chuyến đi'
              placeholder='Tìm chuyến đi'
              onChange={e => setQ(e.target.value)}
              className='h-10 w-48 rounded-md border border-input bg-card pr-3 pl-8 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
            />
          </div>
          <ToggleGroup
            type='single'
            value={status}
            className='rounded-md bg-secondary p-0.5'
            onValueChange={v => v && setStatus(v as 'ended' | 'active')}
          >
            <ToggleGroupItem value='active' className='h-9 px-3 text-sm'>
              Đang hoạt động
            </ToggleGroupItem>
            <ToggleGroupItem value='ended' className='h-9 px-3 text-sm'>
              Đã kết thúc
            </ToggleGroupItem>
          </ToggleGroup>
          <Button onClick={() => setCreating(true)}>
            <PlusIcon /> Tạo chuyến đi
          </Button>
        </div>
      </div>

      {isPending ? (
        <div className='grid gap-5 sm:grid-cols-2 lg:grid-cols-3'>
          {[0, 1, 2].map(i => (
            <Skeleton key={i} className='h-64' />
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
            q
              ? 'Không có chuyến đi nào khớp'
              : status === 'ended'
                ? 'Chưa có chuyến đi nào kết thúc'
                : 'Bạn chưa có chuyến đi nào'
          }
          action={
            !q && status === 'active' ? (
              <Button onClick={() => setCreating(true)}>
                <PlusIcon /> Tạo chuyến đi
              </Button>
            ) : undefined
          }
        />
      ) : (
        <div className='grid gap-5 sm:grid-cols-2 lg:grid-cols-3'>
          {data.items.map((t, i) => (
            <Reveal key={t.id} index={i % 3}>
              <ContentCard
                interactive
                title={t.name}
                imageAlt={t.name}
                subtitleLines={1}
                className='h-full'
                image={t.coverUrl}
                href={ROUTES.TRIPS.DETAIL(t.id)}
                eyebrow={t.archived ? 'Đã lưu trữ' : tripStatus(t).label}
                subtitle={
                  t.lastMessage
                    ? `${t.lastMessage.authorName}: ${stripRefs(t.lastMessage.text)}`
                    : undefined
                }
                note={
                  declarationLine(t) ??
                  (t.startDate
                    ? formatDateRange(t.startDate, t.endDate)
                    : undefined)
                }
                badge={
                  t.hasUnread ? (
                    <Badge size='sm' variant='kinetic'>
                      Tin mới
                    </Badge>
                  ) : undefined
                }
              />
            </Reveal>
          ))}
        </div>
      )}
      <CreateTripDialog open={creating} onOpenChange={setCreating} />
    </div>
  );
}
