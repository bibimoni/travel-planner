'use client';

import type { PlanDetail } from '@/modules/plans/types';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { ArrowLeftIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { EmptyState } from '@/shared/components/EmptyState';
import { formatVnd, formatWeekdayDate } from '@/shared/lib/format';
import { usePlanDetail } from '@/modules/plans/services/plans.query';
import { GinPlanDetail } from '@/modules/assistant-mock/components/GinPlanDetail';
import { PlaceDetailDialog } from '@/modules/places/components/PlaceDetailDialog';

const toPoints = (stops: PlanDetail['days'][number]['stops']) =>
  stops.map(s => ({
    x: ((s.mapX ?? 50) / 100) * 320,
    y: ((s.mapY ?? 50) / 100) * 240,
  }));

export function PlanDetailPage(props: { tripId: string; planId: string }) {
  return isGinTripId(props.tripId) ? (
    <GinPlanDetail {...props} />
  ) : (
    <MockPlanDetail {...props} />
  );
}

/** Plan detail (UC-07-0004): overview, fit per member, day by day with times and costs. */
function MockPlanDetail({
  tripId,
  planId,
}: {
  tripId: string;
  planId: string;
}) {
  const { data, isError, isPending } = usePlanDetail(tripId, planId);
  const [day, setDay] = useState(0);
  const [place, setPlace] = useState<null | string>(null);

  const back = (
    <Link
      href={ROUTES.TRIPS.TAB(tripId, 'itinerary')}
      className='mb-4 inline-flex items-center gap-1.5 text-sm font-bold text-primary hover:underline'
    >
      <ArrowLeftIcon className='size-4' /> Về chuyến đi
    </Link>
  );

  if (isPending)
    return (
      <div className='container-app space-y-4 py-6'>
        <Skeleton className='h-10 w-64' />
        <Skeleton className='h-64' />
      </div>
    );
  if (isError || !data) {
    return (
      <div className='container-app py-6'>
        {back}
        <EmptyState
          title='Phương án không còn khả dụng'
          description='Phương án có thể đã bị xóa hoặc kết quả gợi ý đã hết hạn.'
        />
      </div>
    );
  }

  const d = data.days[Math.min(day, data.days.length - 1)];
  const p = data.plan;

  return (
    <div className='container-app py-6'>
      {back}
      <h1 className='text-2xl font-bold tracking-[-0.02em]'>
        {p.label !== '·' && `Phương án ${p.label} · `}
        {p.title}
      </h1>
      <p className='tnum mt-1 text-sm text-muted-foreground'>
        {p.dayCount} ngày · {p.stopCount} điểm · {p.walkingKm} km đi bộ · ~
        {formatVnd(data.totalCost)}/người · hợp ý {p.fitScore}%
      </p>

      {data.invalidPlaces.length > 0 && (
        <p
          role='alert'
          className='mt-3 rounded-md border border-destructive/40 bg-destructive-tint p-3 text-sm text-destructive-text'
        >
          Phương án có địa điểm đã ngừng hoạt động:{' '}
          {data.invalidPlaces.join(', ')}. Không thể chốt phương án này.
        </p>
      )}

      <section className='mt-5' aria-label='Mức hợp với từng thành viên'>
        <h2 className='mb-2 text-sm font-bold'>Mức hợp với từng thành viên</h2>
        <ul className='grid gap-2 sm:grid-cols-2 lg:grid-cols-3'>
          {data.memberFit.map(m => (
            <li
              key={m.user.id}
              className='flex items-center gap-3 rounded-lg bg-card p-3 shadow-card'
            >
              <UserAvatar size='sm' user={m.user} />
              <div className='min-w-0 flex-1'>
                <p className='truncate text-sm font-semibold'>
                  {m.user.fullName}
                </p>
                <p className='text-xs text-muted-foreground'>
                  {m.note ?? 'Theo các mục họ chia sẻ'}
                </p>
              </div>
              <span className='tnum font-bold text-primary'>
                {m.score === null ? '—' : `${m.score}%`}
              </span>
            </li>
          ))}
        </ul>
      </section>

      <div className='mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 lg:grid-cols-[minmax(0,1fr)_380px]'>
        <section>
          {data.days.length > 1 && (
            <div
              role='tablist'
              aria-label='Ngày'
              className='mb-3 flex gap-1 rounded-md bg-secondary p-1'
            >
              {data.days.map((x, i) => (
                <button
                  role='tab'
                  key={x.date}
                  aria-selected={i === day}
                  onClick={() => setDay(i)}
                  className={cn(
                    'flex-1 rounded py-1.5 text-sm font-semibold',
                    i === day ? 'bg-card shadow-card' : 'text-muted-foreground'
                  )}
                >
                  Ngày {i + 1}
                </button>
              ))}
            </div>
          )}
          <h2 className='mb-3 font-bold'>{d && formatWeekdayDate(d.date)}</h2>
          <ol className='space-y-3'>
            {d?.stops.map(s => (
              <li key={s.id}>
                <button
                  type='button'
                  onClick={() => s.placeId && setPlace(s.placeId)}
                  className='flex w-full items-center gap-3 rounded-lg bg-card p-3 text-left shadow-card transition hover:shadow-card-hover'
                >
                  <span className='tnum w-24 shrink-0 text-sm font-bold'>
                    {s.time}
                    {s.leaveTime && ` – ${s.leaveTime}`}
                  </span>
                  {s.imageUrl && (
                    <span className='relative size-12 shrink-0 overflow-hidden rounded-md'>
                      <Image
                        fill
                        alt=''
                        sizes='48px'
                        src={s.imageUrl}
                        className='object-cover'
                      />
                    </span>
                  )}
                  <span className='min-w-0 flex-1'>
                    <span className='block font-semibold'>
                      {s.order}. {s.placeName}
                    </span>
                    <span className='block truncate text-xs text-muted-foreground'>
                      {s.detail}
                    </span>
                  </span>
                  <span className='tnum text-sm font-semibold'>
                    {s.cost ? formatVnd(s.cost) : 'Miễn phí'}
                  </span>
                </button>
              </li>
            ))}
          </ol>
        </section>
        <div className='relative aspect-[4/3] self-start overflow-hidden rounded-lg border bg-card shadow-card lg:sticky lg:top-20'>
          {d && <RouteMap key={day} stops={toPoints(d.stops)} />}
        </div>
      </div>

      <div className='mt-6'>
        <Button asChild variant='outline'>
          <Link href={ROUTES.TRIPS.COMPARE(tripId, planId)}>
            So sánh với phương án khác
          </Link>
        </Button>
      </div>
      <PlaceDetailDialog
        placeId={place}
        tripId={tripId}
        onClose={() => setPlace(null)}
      />
    </div>
  );
}
