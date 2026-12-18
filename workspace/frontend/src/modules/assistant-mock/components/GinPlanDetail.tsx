'use client';

import type { PlanItem } from '../types';

import { useState } from 'react';

import Link from 'next/link';
import dynamic from 'next/dynamic';
import { useQuery } from '@tanstack/react-query';
import {
  SunIcon,
  MoonIcon,
  SunriseIcon,
  BookmarkIcon,
  ArrowLeftIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { formatVnd, formatTime, formatWeekdayDate } from '@/shared/lib/format';

import { planDate, legMinutes } from '../planView';
import { assistantApi } from '../services/assistant.api';
import { useKeepAssistantPlan } from './AssistantPlanResults';

const LeafletMap = dynamic(() => import('@/shared/components/LeafletMap'), {
  ssr: false,
  loading: () => <Skeleton className='size-full' />,
});

const PERIODS = [
  { from: 0, label: 'Sáng', key: 'morning', Icon: SunriseIcon },
  { from: 12, Icon: SunIcon, label: 'Chiều', key: 'afternoon' },
  { from: 18, label: 'Tối', key: 'evening', Icon: MoonIcon },
] as const;

const periodOf = (item: PlanItem) => {
  const hour = new Date(item.arriveAt).getHours();
  return PERIODS.findLast(p => hour >= p.from)!.key;
};

const money = (amount: number) => (amount ? formatVnd(amount) : 'Miễn phí');

/** Plan detail of a real trip (UC-07-0004): stats, day by day and the map. */
export function GinPlanDetail({
  tripId,
  planId,
}: {
  tripId: string;
  planId: string;
}) {
  const plan = useQuery({
    queryFn: () => assistantApi.getPlan(tripId, planId),
    queryKey: ['trips', tripId, 'assistant-plan', planId],
  });
  const keepPlan = useKeepAssistantPlan(tripId);
  const [day, setDay] = useState(0);
  const [pick, setPick] = useState(0);
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);

  const back = (
    <Link
      href={ROUTES.TRIPS.TAB(tripId, 'itinerary')}
      className='inline-flex items-center gap-1.5 text-sm font-bold text-primary hover:underline'
    >
      <ArrowLeftIcon className='size-4' /> Về chuyến đi
    </Link>
  );

  if (plan.isPending)
    return (
      <div className='container-app space-y-4 py-6'>
        <Skeleton className='h-10 w-64' />
        <Skeleton className='h-64' />
      </div>
    );
  if (plan.isError)
    return (
      <div className='container-app space-y-4 py-6'>
        {back}
        <EmptyState
          title='Phương án không còn khả dụng'
          description='Phương án có thể đã bị xóa hoặc kết quả gợi ý đã hết hạn.'
        />
      </div>
    );

  const p = plan.data;
  const current = p.days[Math.min(day, p.days.length - 1)];
  const items = current?.items ?? [];
  const travel = items.reduce((sum, _, i) => sum + legMinutes(items, i), 0);
  const stats = [
    { value: money(p.totalCostVnd), label: 'Chi phí cả phương án' },
    {
      label: 'Chi phí trong ngày',
      value: money(items.reduce((sum, x) => sum + x.estCostVnd, 0)),
    },
    { label: 'Số điểm trong ngày', value: `${items.length} điểm` },
    { label: 'Giữa các điểm', value: `${travel} phút` },
  ];

  const keep = async () => {
    setBusy(true);
    try {
      await keepPlan(p.id, name.trim());
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className='container-app space-y-4 py-6'>
      {back}
      <h1 className='text-2xl font-bold tracking-[-0.02em]'>
        {p.title || 'Phương án gợi ý'}
      </h1>

      <div className='flex flex-wrap items-end justify-between gap-3'>
        <div role='tablist' aria-label='Ngày' className='flex flex-wrap gap-2'>
          {p.days.map((d, i) => (
            <button
              role='tab'
              key={d.day}
              aria-selected={d === current}
              onClick={() => {
                setDay(i);
                setPick(0);
              }}
              className={cn(
                'rounded-lg border px-4 py-2 text-left',
                d === current ? 'bg-ink text-white' : 'bg-card'
              )}
            >
              <span className='block text-sm font-bold'>
                {formatWeekdayDate(planDate(p.startDate, d.day))}
              </span>
              <span className='block text-xs'>{d.items.length} điểm</span>
            </button>
          ))}
        </div>
        {p.status === 'kept' ? (
          <p className='flex items-center gap-1.5 text-sm font-bold text-primary'>
            <BookmarkIcon className='size-4' /> Đã giữ
            {p.keptByName && ` bởi ${p.keptByName}`}
          </p>
        ) : (
          <div className='flex gap-2'>
            <Input
              value={name}
              aria-label='Tên phương án'
              placeholder='Tên phương án (không bắt buộc)'
              onChange={event => setName(event.target.value)}
            />
            <Button disabled={busy} onClick={() => void keep()}>
              {busy ? 'Đang giữ…' : 'Giữ phương án'}
            </Button>
          </div>
        )}
      </div>

      <dl className='grid grid-cols-2 divide-x rounded-lg border bg-card shadow-card lg:grid-cols-4'>
        {stats.map(s => (
          <div key={s.label} className='p-4'>
            <dt className='text-xs text-muted-foreground'>{s.label}</dt>
            <dd className='tnum text-xl font-bold'>{s.value}</dd>
          </div>
        ))}
      </dl>

      <div className='grid gap-5 lg:grid-cols-[minmax(0,1fr)_360px]'>
        <div className='grid content-start gap-4 sm:grid-cols-3'>
          {PERIODS.map(({ key, Icon, label }) => (
            <section key={key} aria-label={label}>
              <h2 className='mb-3 flex items-center gap-2 border-b-2 border-ink pb-2 font-bold'>
                <Icon className='size-4 text-kinetic' /> {label}
              </h2>
              <ol className='space-y-2'>
                {items.map((item, i) =>
                  periodOf(item) !== key ? null : (
                    <li key={item.seq}>
                      {i > 0 && (
                        <p className='mb-2 border-l-2 border-dashed pl-3 text-xs text-muted-foreground'>
                          Di chuyển {legMinutes(items, i)} phút
                        </p>
                      )}
                      <button
                        type='button'
                        aria-pressed={i === pick}
                        onClick={() => setPick(i)}
                        className={cn(
                          'w-full rounded-lg border bg-card p-3 text-left shadow-card',
                          i === pick && 'border-primary'
                        )}
                      >
                        <span className='tnum block text-xs text-muted-foreground'>
                          {formatTime(item.arriveAt)} –{' '}
                          {formatTime(item.departAt)}
                        </span>
                        <span className='mt-1 flex items-start gap-2 text-sm font-bold'>
                          <span className='grid size-5 shrink-0 place-items-center rounded-full bg-primary text-[11px] text-white'>
                            {i + 1}
                          </span>
                          {item.placeName}
                        </span>
                        <span className='mt-1 block text-xs text-muted-foreground'>
                          {[item.category, money(item.estCostVnd)]
                            .filter(Boolean)
                            .join(' · ')}
                        </span>
                      </button>
                    </li>
                  )
                )}
              </ol>
              {!items.some(item => periodOf(item) === key) && (
                <p className='text-xs text-muted-foreground'>Không có điểm.</p>
              )}
            </section>
          ))}
        </div>
        <div className='space-y-2 lg:sticky lg:top-20 lg:self-start'>
          <div className='relative h-[440px] overflow-hidden rounded-lg border bg-card shadow-card'>
            {items.length > 0 && (
              <LeafletMap
                onSelect={setPick}
                current={Math.min(pick, items.length - 1)}
                stops={items.map(item => ({
                  lat: item.lat,
                  lon: item.lon,
                  id: item.placeId,
                  title: item.placeName,
                  detail: `${formatTime(item.arriveAt)} – ${formatTime(item.departAt)}`,
                }))}
              />
            )}
          </div>
          <p className='text-xs text-muted-foreground'>
            Đường nối chỉ minh hoạ thứ tự đi, không phải đường phố.
          </p>
        </div>
      </div>
    </div>
  );
}
