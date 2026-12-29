'use client';

import type { PlanDetail } from '@/modules/plans/types';

import { useState } from 'react';

import dynamic from 'next/dynamic';

import { cn } from '@/shared/lib/utils';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { formatVnd, formatWeekdayDate } from '@/shared/lib/format';

import { usePlanLegs, hasStraightLine } from '../services/plans.query';

const CompareMap = dynamic(() => import('@/shared/components/CompareMap'), {
  ssr: false,
  loading: () => <Skeleton className='size-full' />,
});

const TAGS = ['A', 'B'] as const;
const visits = ({ days }: PlanDetail) =>
  new Set(days.flatMap(d => d.stops).map(s => s.placeId));

/** Two plans of a real trip day by day, and the chosen day on one map (UC-07-0005 steps 2 to 4). */
export function CompareDays({
  names,
  plans,
  tripId,
  colors,
}: {
  tripId: string;
  names: readonly [string, string];
  colors: readonly [string, string];
  plans: readonly [PlanDetail, PlanDetail];
}) {
  const [picked, setPicked] = useState(0);
  const count = Math.max(...plans.map(p => p.days.length));
  const day = Math.min(picked, count - 1);
  const sides = plans.map(p => p.days[day]);
  const legsA = usePlanLegs(tripId, plans[0].plan.id);
  const legsB = usePlanLegs(tripId, plans[1].plan.id);
  // These days cover every date, so position + 1 is Gin's day number.
  const legs = [legsA(day + 1), legsB(day + 1)];
  const straight = sides.some(
    (side, i) => !!side?.stops.length && hasStraightLine(legs[i])
  );

  return (
    <section className='mt-6 space-y-3' aria-label='So sánh từng ngày'>
      <h2 className='font-bold'>Từng ngày</h2>
      <div role='tablist' aria-label='Ngày' className='flex flex-wrap gap-2'>
        {Array.from({ length: count }, (_, i) => (
          <button
            key={i}
            role='tab'
            type='button'
            aria-selected={i === day}
            onClick={() => setPicked(i)}
            className={cn(
              'rounded-full border px-4 py-1.5 text-sm font-bold',
              i === day ? 'bg-ink text-white' : 'bg-card'
            )}
          >
            Ngày {i + 1}
          </button>
        ))}
      </div>
      <div className='grid gap-3 sm:grid-cols-2'>
        {sides.map((side, i) => {
          const stops = side?.stops ?? [];
          const others = visits(plans[1 - i]!);
          return (
            <div key={TAGS[i]} className='rounded-lg bg-card p-3 shadow-card'>
              <p className='flex items-center gap-2 text-sm font-bold'>
                <span
                  style={{ background: colors[i] }}
                  className='grid size-6 place-items-center rounded-full text-xs text-white'
                >
                  {TAGS[i]}
                </span>
                {names[i]}
              </p>
              <p className='tnum mt-1 text-xs text-muted-foreground'>
                {!side
                  ? 'Không có ngày tương ứng'
                  : [
                      formatWeekdayDate(side.date),
                      stops.length
                        ? `${stops[0]!.time} – ${stops.at(-1)!.leaveTime}`
                        : 'Không có điểm nào',
                      formatVnd(
                        stops.reduce((sum, s) => sum + (s.cost ?? 0), 0)
                      ),
                    ].join(' · ')}
              </p>
              <ol className='mt-2 space-y-1.5 text-sm'>
                {stops.map((s, n) => (
                  <li key={s.id}>
                    <span className='tnum font-semibold'>
                      {TAGS[i]}
                      {n + 1} · {s.time}
                    </span>{' '}
                    {s.placeName}
                    {!others.has(s.placeId) && (
                      <span className='ml-2 rounded bg-secondary px-1.5 py-0.5 text-xs font-bold'>
                        Chỉ có ở {TAGS[i]}
                      </span>
                    )}
                  </li>
                ))}
              </ol>
            </div>
          );
        })}
      </div>
      <div className='relative h-80 overflow-hidden rounded-lg border bg-card shadow-card'>
        <CompareMap
          routes={sides.map((side, i) => ({
            tag: TAGS[i]!,
            legs: legs[i],
            dashed: i === 1,
            color: colors[i]!,
            stops: (side?.stops ?? []).map(s => ({
              id: s.id,
              lat: s.lat!,
              lon: s.lon!,
              title: s.placeName,
            })),
          }))}
        />
      </div>
      <p className='text-xs text-muted-foreground'>
        A là nét liền, B là nét đứt.{' '}
        {straight &&
          'Đoạn nối thẳng chỉ minh hoạ thứ tự đi, không phải đường phố. '}
        Chi phí từng ngày chưa gồm chỗ ở.
      </p>
    </section>
  );
}
