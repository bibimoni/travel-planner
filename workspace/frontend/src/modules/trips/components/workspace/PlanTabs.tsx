'use client';

import type { KeptPlan, ItineraryStop } from '@/modules/plans/types';

import { useState } from 'react';

import Image from 'next/image';
import { SparklesIcon, ArrowRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { formatVnd, formatWeekdayDate } from '@/shared/lib/format';
import {
  useItinerary,
  useKeptPlans,
} from '@/modules/plans/services/plans.query';

type PlanProps = {
  tripId: string;
  planId?: string;
  onSelectPlan: (id: string) => void;
};

/** Plan cards + the selected plan's itinerary, day by day. */
function usePlanView({ tripId, planId, onSelectPlan }: PlanProps) {
  const plans = useKeptPlans(tripId);
  const selected = plans.data?.find(p => p.id === planId) ?? plans.data?.[0];
  const itinerary = useItinerary(tripId, selected?.id);
  const [day, setDay] = useState(0);
  const days = itinerary.data?.days ?? [];
  const current = days[Math.min(day, Math.max(0, days.length - 1))];
  return {
    day,
    days,
    plans,
    setDay,
    current,
    selected,
    itinerary,
    onSelectPlan,
  };
}

function PlanCard({
  plan,
  active,
  onClick,
}: {
  plan: KeptPlan;
  active: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type='button'
      onClick={onClick}
      aria-pressed={active}
      className={cn(
        'rounded-lg border-2 bg-card p-3 text-left transition-[border-color,box-shadow] outline-none focus-visible:ring-2 focus-visible:ring-ring',
        active
          ? 'border-primary shadow-card'
          : 'border-transparent shadow-card hover:border-input'
      )}
    >
      <p className='font-bold'>Phương án {plan.label}</p>
      <p className='text-xs text-muted-foreground'>
        {plan.title} · hợp ý {plan.fitScore}%
      </p>
      <p className='mt-1 text-xs text-subtle-foreground'>
        Giữ bởi {plan.keptBy.fullName}
      </p>
    </button>
  );
}

function Loading() {
  return (
    <div className='space-y-3'>
      <Skeleton className='h-20' />
      <Skeleton className='h-40' />
    </div>
  );
}

/** Tab "Lịch trình". */
export function ItineraryTab(props: PlanProps & { readOnly: boolean }) {
  const v = usePlanView(props);
  if (v.plans.isPending) return <Loading />;
  if (v.plans.isError)
    return (
      <EmptyState
        title='Chưa tải được lịch trình'
        action={
          <Button variant='outline' onClick={() => v.plans.refetch()}>
            Tải lại
          </Button>
        }
      />
    );

  const list = v.plans.data;
  return (
    <div className='space-y-5'>
      <div className='flex items-center justify-between gap-2'>
        <h2 className='text-lg font-bold'>Phương án đã giữ · {list.length}</h2>
        {/* Suggesting plans arrives with group 07 (UC-07-0001). */}
        <Button
          disabled
          size='sm'
          title='Sắp có'
          variant='outline'
          className='border-private/40 bg-private-tint text-private'
        >
          <SparklesIcon /> Gợi ý phương án
        </Button>
      </div>

      {list.length === 0 ? (
        <EmptyState
          title='Chưa có phương án nào được giữ'
          description='Mỗi người khai báo yêu cầu cá nhân ở tab Khai báo, rồi nhờ HarmoTrek gợi ý phương án cho cả nhóm.'
        />
      ) : (
        <>
          <div className='grid grid-cols-2 gap-3'>
            {list.map(p => (
              <PlanCard
                plan={p}
                key={p.id}
                active={p.id === v.selected?.id}
                onClick={() => {
                  v.onSelectPlan(p.id);
                  v.setDay(0);
                }}
              />
            ))}
          </div>

          {v.itinerary.isPending ? (
            <Loading />
          ) : v.current ? (
            <section>
              <div className='mb-3 flex items-center justify-between gap-2'>
                <h3 className='font-bold'>
                  {formatWeekdayDate(v.current.date)} · Phương án{' '}
                  {v.selected?.label}
                </h3>
                {v.selected && (
                  <span className='tnum text-xs text-muted-foreground'>
                    {v.selected.walkingKm} km · ~
                    {formatVnd(v.selected.costPerPerson)}/người
                  </span>
                )}
              </div>
              {v.days.length > 1 && (
                <div
                  role='tablist'
                  aria-label='Ngày'
                  className='mb-3 flex gap-1 rounded-md bg-secondary p-1'
                >
                  {v.days.map((d, i) => (
                    <button
                      role='tab'
                      key={d.date}
                      aria-selected={i === v.day}
                      onClick={() => v.setDay(i)}
                      className={cn(
                        'flex-1 rounded py-1 text-sm font-semibold',
                        i === v.day
                          ? 'bg-card shadow-card'
                          : 'text-muted-foreground'
                      )}
                    >
                      Ngày {i + 1}
                    </button>
                  ))}
                </div>
              )}
              <ol className='relative space-y-3 before:absolute before:top-3 before:bottom-3 before:left-[63px] before:w-0.5 before:bg-border'>
                {v.current.stops.map((s, i) => (
                  <Stop stop={s} key={s.id} first={i === 0} />
                ))}
              </ol>
            </section>
          ) : null}

          <Button
            variant='outline'
            className='w-full'
            disabled={list.length < 2}
            title={list.length < 2 ? 'Cần ít nhất hai phương án' : 'Sắp có'}
          >
            So sánh Phương án A và B <ArrowRightIcon />
          </Button>
        </>
      )}
    </div>
  );
}

function Stop({ stop, first }: { first: boolean; stop: ItineraryStop }) {
  return (
    <li className='relative grid grid-cols-[44px_22px_1fr] items-center gap-3'>
      <span className='tnum text-xs text-muted-foreground'>{stop.time}</span>
      <span
        className={cn(
          'z-10 grid size-[22px] place-items-center rounded-full text-[11px] font-bold text-white ring-2 ring-background',
          first ? 'bg-kinetic' : 'bg-primary'
        )}
      >
        {stop.order}
      </span>
      <span className='flex items-center gap-3'>
        {stop.imageUrl && (
          <span className='relative size-12 shrink-0 overflow-hidden rounded-md'>
            <Image
              fill
              alt=''
              sizes='48px'
              src={stop.imageUrl}
              className='object-cover'
            />
          </span>
        )}
        <span className='min-w-0'>
          <strong className='block text-sm'>{stop.placeName}</strong>
          <span className='block text-xs text-muted-foreground'>
            {stop.detail}
          </span>
        </span>
      </span>
    </li>
  );
}

/** Tab "Bản đồ": the day's route (frame ws-map). */
export function MapTab(props: PlanProps) {
  const v = usePlanView(props);
  const [pick, setPick] = useState(0);
  if (v.plans.isPending || v.itinerary.isPending) return <Loading />;
  if (!v.selected || !v.current)
    return (
      <EmptyState
        title='Chưa có lịch trình để hiển thị'
        description='Giữ một phương án để xem tuyến đi trên bản đồ.'
      />
    );

  const stops = v.current.stops;
  const at = stops[Math.min(pick, stops.length - 1)]!;
  const points = stops.map(s => ({
    x: ((s.mapX ?? 50) / 100) * 320,
    y: ((s.mapY ?? 50) / 100) * 240,
  }));

  return (
    <div className='space-y-3'>
      <div className='relative aspect-[4/3] overflow-hidden rounded-lg border bg-card shadow-card'>
        <RouteMap stops={points} current={Math.min(pick, stops.length - 1)} />
      </div>
      <ul aria-label='Các điểm' className='flex flex-wrap gap-1.5'>
        {stops.map((s, i) => (
          <li key={s.id}>
            <button
              aria-pressed={i === pick}
              onClick={() => setPick(i)}
              className={cn(
                'flex items-center gap-1.5 rounded-full border py-1 pr-3 pl-1 text-xs font-semibold',
                i === pick
                  ? 'border-kinetic bg-kinetic-tint text-kinetic-text'
                  : 'border-input bg-card'
              )}
            >
              <span
                className={cn(
                  'grid size-5 place-items-center rounded-full text-[10px] text-white',
                  i === pick ? 'bg-kinetic' : 'bg-primary'
                )}
              >
                {s.order}
              </span>
              {s.placeName}
            </button>
          </li>
        ))}
      </ul>
      <div className='flex items-center gap-3 rounded-lg border bg-card p-3 shadow-card'>
        {at.imageUrl && (
          <span className='relative size-14 shrink-0 overflow-hidden rounded-md'>
            <Image
              fill
              alt=''
              sizes='56px'
              src={at.imageUrl}
              className='object-cover'
            />
          </span>
        )}
        <div className='min-w-0'>
          <p className='font-bold'>
            {at.order}. {at.placeName} · {at.time}
          </p>
          <p className='text-sm text-muted-foreground'>{at.detail}</p>
        </div>
      </div>
      <p className='flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground'>
        <span className='flex items-center gap-1.5'>
          <span className='h-0.5 w-5 bg-primary' /> Tuyến Phương án{' '}
          {v.selected.label}
        </span>
        <span className='flex items-center gap-1.5'>
          <span className='h-0.5 w-5 border-t-2 border-dotted border-[#EA580C]' />{' '}
          Phố đi bộ (tối T6–CN)
        </span>
        <span className='flex items-center gap-1.5'>
          <span className='h-0.5 w-5 border-t-2 border-dashed border-input' />{' '}
          Đường tàu
        </span>
      </p>
    </div>
  );
}
