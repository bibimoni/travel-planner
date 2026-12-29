'use client';

import type { PlanItem } from '../types';

import { useState } from 'react';

import Link from 'next/link';
import dynamic from 'next/dynamic';
import { useRouter, useSearchParams } from 'next/navigation';
import {
  SunIcon,
  MoonIcon,
  HouseIcon,
  SunriseIcon,
  BookmarkIcon,
  ArrowLeftIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { useTrip } from '@/modules/trips/services/trips.query';
import { toMemberFit } from '@/modules/plans/services/plans.gin';
import { MemberFitList } from '@/modules/plans/components/MemberFitList';
import { formatVnd, formatTime, formatWeekdayDate } from '@/shared/lib/format';
import {
  usePlanLegs,
  hasStraightLine,
  STRAIGHT_LINE_NOTE,
} from '@/modules/plans/services/plans.query';

import { useMapPlaces } from '../useMapPlaces';
import { RemovePlanButton } from './RemovePlanButton';
import { usePlan, FinalizePlan } from './FinalizePlan';
import { useKeepAssistantPlan } from './AssistantPlanResults';
import {
  feeText,
  planDate,
  legMinutes,
  categoryLabel,
  distanceLabel,
  durationLabel,
} from '../planView';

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
  return PERIODS.findLast(p => hour >= p.from)!;
};

const money = (amount: number) => (amount ? formatVnd(amount) : 'Miễn phí');

/** The tickets of a day for one person, without calling an unknown one free. */
const dayFees = (items: PlanItem[]) => {
  const total = items.reduce((sum, item) => sum + item.estCostVnd, 0);
  const unknown = items.filter(item => item.feeUnknown).length;
  if (!unknown) return total ? `${money(total)} mỗi người` : money(total);
  return `${total ? `${money(total)} mỗi người, ` : ''}${unknown} điểm chưa rõ giá vé`;
};

/** Plan detail of a real trip (UC-07-0004): stats, day by day and the map. */
export function GinPlanDetail({
  tripId,
  planId,
}: {
  tripId: string;
  planId: string;
}) {
  const trip = useTrip(tripId).data;
  const plan = usePlan(tripId, planId);
  const keepPlan = useKeepAssistantPlan(tripId);
  const places = useMapPlaces();
  const legsOf = usePlanLegs(tripId, planId);
  const number = useSearchParams().get('n') ?? '';
  const router = useRouter();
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
  const open =
    !!trip && !trip.archived && trip.status !== 'ended' && !p.invalidated;
  const inForce = p.id === trip?.scheduleId;
  const current = p.days[Math.min(day, p.days.length - 1)];
  const items = current?.items ?? [];
  const legs = legsOf(current?.day);
  const hotel = (id?: string) => places.data?.find(x => x.id === id);
  const lodging = hotel(current?.startBase);
  const travel = items.reduce((sum, _, i) => sum + legMinutes(items, i), 0);
  const summary = [
    `${items.length} điểm`,
    `tổng thời gian đi lại khoảng ${durationLabel(travel)}`,
    `vé tham quan trong ngày: ${dayFees(items)}`,
    `cả phương án${p.people ? ` cho ${p.people} người` : ''}: ${money(p.totalCostVnd)}, gồm đi lại và chỗ ở`,
    ...(p.costPerPersonVnd === undefined
      ? []
      : [`mỗi người khoảng ${money(p.costPerPersonVnd)}`]),
  ];
  const lodgingRow = (label: string, stop: PlanItem, base = lodging) =>
    base && (
      <div className='flex items-center gap-3 rounded-lg border border-dashed bg-card p-3'>
        <span className='grid size-7 shrink-0 place-items-center rounded-full bg-ink text-white'>
          <HouseIcon className='size-4' />
        </span>
        <div className='min-w-0 text-sm'>
          <p className='text-xs text-muted-foreground'>
            {label} · cách {distanceLabel(base, stop)}
          </p>
          <p className='truncate font-bold'>{base.name}</p>
        </div>
      </div>
    );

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
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <h1 className='text-2xl font-bold tracking-[-0.02em]'>
          {p.title || `Phương án ${number}`.trim()}
        </h1>
        {p.status === 'kept' ? (
          <div className='flex flex-wrap items-center gap-3'>
            <p className='flex items-center gap-1.5 text-sm font-bold text-primary'>
              <BookmarkIcon className='size-4' /> Đã giữ
              {p.keptByName && ` bởi ${p.keptByName}`}
            </p>
            {trip && (
              <RemovePlanButton
                plan={p}
                trip={trip}
                onRemoved={() =>
                  router.push(ROUTES.TRIPS.TAB(tripId, 'itinerary'))
                }
              />
            )}
            {trip && <FinalizePlan plan={p} trip={trip} />}
          </div>
        ) : open ? (
          <div className='flex gap-2'>
            <Input
              value={name}
              className='w-64'
              aria-label='Tên phương án'
              placeholder='Đặt tên (không bắt buộc)'
              onChange={event => setName(event.target.value)}
            />
            <Button disabled={busy} onClick={() => void keep()}>
              {busy ? 'Đang giữ…' : 'Giữ phương án'}
            </Button>
          </div>
        ) : null}
      </div>
      {inForce && (
        <FormAlert tone='success'>
          Đây là lịch trình đang có hiệu lực của chuyến đi.{' '}
          <Link
            className='font-bold underline'
            href={ROUTES.TRIPS.LIVE(tripId)}
          >
            Xem lịch trình
          </Link>
        </FormAlert>
      )}
      {p.invalidated && (
        <FormAlert>
          Phương án đã mất hiệu lực vì nhóm đã thay đổi. Phương án này không
          chốt được nữa.
        </FormAlert>
      )}
      {!!p.invalidPlaces?.length && (
        <FormAlert>
          Đã ngừng hoạt động: {p.invalidPlaces.map(x => x.name).join(', ')}.
          Phương án này không chốt được nữa.
        </FormAlert>
      )}

      {!!p.fits?.length && <MemberFitList fits={toMemberFit(p.fits)} />}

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
              'rounded-full border px-4 py-1.5 text-sm font-bold',
              d === current ? 'bg-ink text-white' : 'bg-card'
            )}
          >
            {formatWeekdayDate(planDate(p.startDate, d.day))}
          </button>
        ))}
      </div>
      <p className='tnum text-sm text-muted-foreground'>
        {summary.join(' · ')}
      </p>

      <div className='grid gap-5 lg:grid-cols-[minmax(0,420px)_minmax(0,1fr)]'>
        <div className='space-y-2'>
          {items[0] && lodgingRow('Xuất phát', items[0])}
          <ol className='space-y-2'>
            {items.map((item, i) => {
              const period = periodOf(item);
              const header =
                i === 0 || periodOf(items[i - 1]!).key !== period.key;
              return (
                <li key={item.seq}>
                  {i > 0 && (
                    <p className='ml-6 border-l-2 border-dashed py-1 pl-4 text-xs text-muted-foreground'>
                      Đi tiếp mất {legMinutes(items, i)} phút ·{' '}
                      {distanceLabel(items[i - 1]!, item)}
                    </p>
                  )}
                  {header && (
                    <h2 className='my-2 flex items-center gap-2 text-sm font-bold'>
                      <period.Icon className='size-4 text-kinetic' />
                      {period.label}
                    </h2>
                  )}
                  <button
                    type='button'
                    aria-pressed={i === pick}
                    onClick={() => setPick(i)}
                    className={cn(
                      'flex w-full gap-3 rounded-lg border bg-card p-3 text-left shadow-card transition-colors',
                      i === pick
                        ? 'border-primary bg-primary-tint-soft'
                        : 'hover:border-input'
                    )}
                  >
                    <span className='grid size-7 shrink-0 place-items-center rounded-full bg-primary text-xs font-bold text-white'>
                      {i + 1}
                    </span>
                    <span className='min-w-0 flex-1'>
                      <span className='block text-sm font-bold'>
                        {item.placeName}
                      </span>
                      <span className='block text-xs text-muted-foreground'>
                        {[categoryLabel(item.category), feeText(item)]
                          .filter(Boolean)
                          .join(' · ')}
                      </span>
                    </span>
                    <span className='tnum shrink-0 text-right text-xs font-semibold text-muted-foreground'>
                      {formatTime(item.arriveAt)}
                      <br />
                      {formatTime(item.departAt)}
                    </span>
                  </button>
                </li>
              );
            })}
          </ol>
          {items.length > 0 &&
            lodgingRow('Về chỗ ở', items.at(-1)!, hotel(current?.endBase))}
        </div>
        <div className='order-first space-y-2 lg:sticky lg:top-20 lg:order-none lg:self-start'>
          <div className='relative h-[360px] overflow-hidden rounded-lg border bg-card shadow-card lg:h-[calc(100dvh-10rem)]'>
            {items.length > 0 && (
              <LeafletMap
                legs={legs}
                onSelect={setPick}
                current={Math.min(pick, items.length - 1)}
                base={lodging && { ...lodging, title: lodging.name }}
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
            Khoảng cách tính theo đường chim bay.{' '}
            {items.length > 0 && hasStraightLine(legs) && STRAIGHT_LINE_NOTE}
          </p>
        </div>
      </div>
    </div>
  );
}
