'use client';

import { useMemo, useState } from 'react';

import { HouseIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { categoryStyle } from '@/modules/places/categoryStyle';
import { LazyLeafletMap } from '@/shared/components/LazyLeafletMap';
import { formatTime, formatWeekdayDate } from '@/shared/lib/format';
import { useMapPlaces } from '@/modules/assistant-mock/useMapPlaces';
import { planDate, categoryLabel } from '@/modules/assistant-mock/planView';
import { useAssistantKeptPlans } from '@/modules/assistant-mock/components/AssistantPlanResults';
import {
  usePlanLegs,
  hasStraightLine,
  STRAIGHT_LINE_NOTE,
} from '@/modules/plans/services/plans.query';

const chip = (active: boolean) =>
  cn(
    'h-11 rounded-full border px-3.5 text-sm font-semibold transition-colors',
    active
      ? 'border-primary bg-primary-tint-soft text-primary'
      : 'border-input bg-card hover:border-primary'
  );

/** Tab "Bản đồ" of a real trip: a kept plan drawn on OpenStreetMap. */
export function GinMapTab({
  tripId,
  planId,
  onSelectPlan,
}: {
  tripId: string;
  planId?: string;
  onSelectPlan: (id: string) => void;
}) {
  const plans = useAssistantKeptPlans(tripId, true);
  const [day, setDay] = useState(0);
  const [pick, setPick] = useState(0);
  const [showOthers, setShowOthers] = useState(false);
  const places = useMapPlaces();
  const selected = plans.data?.find(p => p.id === planId) ?? plans.data?.[0];
  const legsOf = usePlanLegs(tripId, selected?.id);
  // A ngày nghỉ has no stops to draw.
  const days = useMemo(
    () => selected?.days.filter(d => d.items.length) ?? [],
    [selected]
  );
  const current = days[Math.min(day, days.length - 1)];
  const startBase = current?.startBase;
  const lodging = useMemo(() => {
    const base = places.data?.find(p => p.id === startBase);
    return base && { ...base, title: base.name };
  }, [startBase, places.data]);
  // Kept between renders, so picking a stop does not draw the map again.
  const stops = useMemo(
    () =>
      (current?.items ?? []).map(item => ({
        lat: item.lat,
        lon: item.lon,
        id: item.placeId,
        title: item.placeName,
        detail: `${formatTime(item.arriveAt)} – ${formatTime(item.departAt)}`,
      })),
    [current]
  );
  const others = useMemo(() => {
    if (!showOthers) return undefined;
    const inPlan = new Set(stops.map(s => s.id));
    return (places.data ?? [])
      .filter(p => !p.base && !inPlan.has(p.id))
      .map(p => ({
        id: p.id,
        lat: p.lat,
        lon: p.lon,
        title: p.name,
        detail: categoryLabel(p.category),
        color: categoryStyle(p.category).color,
      }));
  }, [stops, showOthers, places.data]);

  if (plans.isPending) return <Skeleton className='h-96 w-full' />;
  if (plans.isError)
    return (
      <EmptyState
        title='Chưa tải được phương án'
        action={
          <Button variant='outline' onClick={() => plans.refetch()}>
            Tải lại
          </Button>
        }
      />
    );

  if (!selected || !current)
    return (
      <EmptyState
        title='Chưa có lịch trình để hiển thị'
        description='Giữ một phương án để xem tuyến đi trên bản đồ.'
      />
    );

  const idx = Math.min(pick, stops.length - 1);
  const legs = legsOf(current.day);

  const hotel = (id?: string) => places.data?.find(p => p.id === id);
  const lodgingRow = (label: string, base = hotel(startBase)) =>
    base && (
      <div className='flex items-center gap-3 px-2 py-1.5'>
        <span className='grid size-6 shrink-0 place-items-center rounded-full bg-ink text-white'>
          <HouseIcon className='size-3.5' />
        </span>
        <strong className='min-w-0 flex-1 truncate text-sm'>{base.name}</strong>
        <span className='text-xs text-muted-foreground'>{label}</span>
      </div>
    );

  return (
    <div className='space-y-3'>
      <div className='flex flex-wrap items-center gap-2'>
        {plans.data.map((p, n) => (
          <button
            key={p.id}
            type='button'
            aria-pressed={p.id === selected.id}
            className={chip(p.id === selected.id)}
            onClick={() => {
              onSelectPlan(p.id);
              setDay(0);
              setPick(0);
            }}
          >
            {p.title || `Phương án ${n + 1}`}
          </button>
        ))}
        <Button
          variant='outline'
          className='ml-auto h-11'
          aria-pressed={showOthers}
          onClick={() => setShowOthers(v => !v)}
        >
          {showOthers ? 'Ẩn địa điểm khác' : 'Hiện địa điểm khác'}
        </Button>
      </div>
      {showOthers && places.isError && (
        <p role='alert' className='text-sm text-destructive'>
          Chưa tải được địa điểm khác.
        </p>
      )}

      <div className='grid items-start gap-4 @4xl:grid-cols-[minmax(0,1fr)_340px]'>
        <div className='space-y-2'>
          <div className='relative h-[400px] overflow-hidden rounded-lg border bg-card shadow-card @4xl:h-[560px]'>
            <LazyLeafletMap
              legs={legs}
              stops={stops}
              current={idx}
              base={lodging}
              others={others}
              wheelZoom={false}
              onSelect={setPick}
            />
          </div>
          {hasStraightLine(legs) && (
            <p className='text-xs text-muted-foreground'>
              {STRAIGHT_LINE_NOTE}
            </p>
          )}
        </div>

        <section className='rounded-lg border bg-card p-4 shadow-card'>
          <h3 className='mb-3 font-bold'>
            {formatWeekdayDate(planDate(selected.startDate, current.day))} ·{' '}
            {stops.length} điểm
          </h3>
          {days.length > 1 && (
            <div
              role='tablist'
              aria-label='Ngày'
              className='mb-3 flex gap-1 rounded-md bg-secondary p-1'
            >
              {days.map((d, i) => (
                <button
                  role='tab'
                  key={d.day}
                  aria-selected={d.day === current.day}
                  onClick={() => {
                    setDay(i);
                    setPick(0);
                  }}
                  className={cn(
                    'min-h-11 flex-1 rounded text-sm font-semibold',
                    d.day === current.day
                      ? 'bg-card shadow-card'
                      : 'text-muted-foreground'
                  )}
                >
                  Ngày {d.day}
                </button>
              ))}
            </div>
          )}
          {lodgingRow('Xuất phát')}
          <ol className='space-y-1'>
            {stops.map((s, i) => (
              <li key={`${s.id}-${i}`}>
                <button
                  type='button'
                  aria-pressed={i === idx}
                  onClick={() => setPick(i)}
                  className={cn(
                    'flex min-h-11 w-full items-center gap-3 rounded-md px-2 py-1.5 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring',
                    i === idx ? 'bg-primary-tint-soft' : 'hover:bg-secondary'
                  )}
                >
                  <span
                    className={cn(
                      'grid size-6 shrink-0 place-items-center rounded-full text-xs font-bold text-white',
                      i === idx ? 'bg-kinetic-hover' : 'bg-primary'
                    )}
                  >
                    {i + 1}
                  </span>
                  <span className='min-w-0 flex-1'>
                    <strong className='block text-sm'>{s.title}</strong>
                    <span className='tnum block text-xs text-muted-foreground'>
                      {s.detail}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ol>
          {lodgingRow('Về chỗ ở', hotel(current.endBase))}
        </section>
      </div>
    </div>
  );
}
