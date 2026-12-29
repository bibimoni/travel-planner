'use client';

import type { ItineraryStop } from '@/modules/plans/types';

import { useMemo, useState, useEffect } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { useRouter, usePathname, useSearchParams } from 'next/navigation';
import {
  CheckIcon,
  PhoneIcon,
  LocateOffIcon,
  ArrowLeftIcon,
  NavigationIcon,
  TriangleAlertIcon,
  SlidersHorizontalIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';
import { diffStops } from '@/modules/tracking/stopDiff';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { usePosition } from '@/modules/tracking/usePosition';
import { useTrip } from '@/modules/trips/services/trips.query';
import { LazyLeafletMap } from '@/shared/components/LazyLeafletMap';
import { formatTime, formatWeekdayDate } from '@/shared/lib/format';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import {
  distanceLabel,
  distanceMetres,
} from '@/modules/assistant-mock/planView';
import {
  useLiveTrip,
  useMarkArrived,
} from '@/modules/tracking/services/tracking.query';
import {
  usePlanLegs,
  hasStraightLine,
  STRAIGHT_LINE_NOTE,
} from '@/modules/plans/services/plans.query';

import { AdjustmentCard } from './AdjustmentCard';
import {
  ReportDialog,
  ExportDialog,
  EndTripDialog,
  TrackingSettingsDialog,
} from './TrackingDialogs';

const toMin = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5));
/** On Vietnam's clock, like the times of the lịch trình, wherever the device is. */
const nowMin = () =>
  toMin(
    new Date().toLocaleTimeString('en-GB', { timeZone: 'Asia/Ho_Chi_Minh' })
  );

/** Minutes since midnight, refreshed every 30 s (step 4: progress follows the clock). */
function useClock() {
  const [now, setNow] = useState(nowMin);
  useEffect(() => {
    const t = setInterval(() => setNow(nowMin()), 30_000);
    return () => clearInterval(t);
  }, []);
  return now;
}

const directions = (s: ItineraryStop) =>
  `https://www.google.com/maps/dir/?api=1&travelmode=walking&destination=${encodeURIComponent(s.lat === undefined ? `${s.placeName}, Hà Nội` : `${s.lat},${s.lon}`)}`;
/** 65 → "1 giờ 5 phút". */
const duration = (min: number) =>
  [min >= 60 && `${Math.floor(min / 60)} giờ`, min % 60 && `${min % 60} phút`]
    .filter(Boolean)
    .join(' ');
const telHref = (phone: string) => `tel:${phone.replace(/\s/g, '')}`;

/**
 * Trip in progress (UC-08-0001, frame on): today's effective itinerary on the
 * map, the next stop, early/late against the plan, and from here the report,
 * settings, export and end-trip flows.
 */
export function LivePage({ tripId }: { tripId: string }) {
  const highlight = useSearchParams().get('adjustment');
  const me = useCurrentUser();
  const trip = useTrip(tripId);
  const live = useLiveTrip(tripId);
  const arrive = useMarkArrived(tripId);
  const now = useClock();
  const [dayPick, setDayPick] = useState<null | number>(null);
  const [mapPick, setMapPick] = useState<null | number>(null);
  // Sub-pages of "Chuyến đi đang diễn ra" (sitemap): /live/report[/alternatives],
  // /live/settings[/export]. "Kết thúc" is a confirmation, not a page.
  const pathname = usePathname();
  const router = useRouter();
  const [sub = '', subsub = ''] = pathname.split('/').slice(4);
  const [ending, setEnding] = useState(false);
  type Dialog = null | 'end' | 'export' | 'report' | 'settings';
  const dialog: Dialog = ending
    ? 'end'
    : sub === 'report'
      ? 'report'
      : sub === 'settings'
        ? subsub === 'export'
          ? 'export'
          : 'settings'
        : null;
  const live$ = `/trips/${tripId}/live`;
  const setDialog = (dlg: Dialog) => {
    if (dlg === 'end') return setEnding(true);
    setEnding(false);
    const path =
      dlg === 'report'
        ? '/report'
        : dlg === 'settings'
          ? '/settings'
          : dlg === 'export'
            ? '/settings/export'
            : '';
    if (dlg) router.push(live$ + path, { scroll: false });
    else router.replace(live$, { scroll: false });
  };

  const d = live.data;
  const dayIndex = dayPick ?? (d && d.todayIndex >= 0 ? d.todayIndex : 0);
  const day = d?.days[dayIndex];
  // The live days carry no number of their own, their stops do.
  const legs = usePlanLegs(tripId, d?.planId)(day?.stops[0]?.day);
  const isToday = !!d && dayIndex === d.todayIndex;
  const gps = d?.settings.gps ?? false;
  const fix = usePosition(gps && isToday && d?.status === 'ongoing');
  // 3.2: GPS off or refused: progress follows the clock only.
  const byTime = !gps || fix === 'denied';

  // Done = I arrived, or (time-only mode) the stop's time is over.
  const done = useMemo(() => {
    if (!day || !d) return new Set<string>();
    // An earlier day of the trip is behind as a whole.
    if (d.status === 'ongoing' && dayIndex < d.todayIndex)
      return new Set(day.stops.map(s => s.id));
    if (!isToday) return new Set<string>();
    // By position, reaching a stop puts the ones before it behind.
    const reached = byTime
      ? -1
      : day.stops.reduce(
          (last, s, i) => (d.arrived.includes(s.id) ? i : last),
          -1
        );
    return new Set(
      day.stops
        .filter(
          (s, i) =>
            i < reached ||
            d.arrived.includes(s.id) ||
            (byTime && toMin(s.leaveTime ?? s.time) <= now)
        )
        .map(s => s.id)
    );
  }, [day, d, dayIndex, isToday, byTime, now]);

  const radius = d?.settings.radiusM ?? 0;
  const here = fix && typeof fix === 'object' ? fix : null;
  const reliable = !!here && here.accuracy <= radius;
  // Step 3: close enough to a stop still ahead means arrived.
  const atStop = reliable
    ? day?.stops.find(
        s =>
          !done.has(s.id) &&
          s.lat !== undefined &&
          distanceMetres(here, { lat: s.lat, lon: s.lon! }) <= radius
      )?.id
    : undefined;
  const { mutate: markArrived } = arrive;
  useEffect(() => {
    if (atStop) markArrived(atStop);
  }, [atStop, markArrived]);
  // Steady lists: the map redraws only when the day, progress or position changes.
  const mapStops = useMemo(
    () =>
      (day?.stops ?? []).map(s => ({
        id: s.id,
        lat: s.lat!,
        lon: s.lon!,
        title: s.placeName,
        passed: done.has(s.id),
        detail: `${s.time} – ${s.leaveTime}`,
      })),
    [day, done]
  );
  const myDot = useMemo(
    () =>
      here
        ? [
            {
              id: 'me',
              lat: here.lat,
              lon: here.lon,
              color: '#2563EB',
              title: 'Vị trí của bạn',
            },
          ]
        : undefined,
    [here]
  );
  // 3.1: a weak signal asks once per stop whether they are there.
  const [notThere, setNotThere] = useState<null | string>(null);

  useEffect(() => {
    if (highlight)
      document
        .getElementById(`adj-${highlight}`)
        ?.scrollIntoView({ block: 'center' });
  }, [highlight, d]);

  if (trip.isPending || live.isPending)
    return (
      <div className='grid h-[calc(100dvh-61px)] gap-4 p-4 lg:grid-cols-[1fr_440px]'>
        <Skeleton />
        <Skeleton />
      </div>
    );
  const failure = ApiError.from(live.error ?? trip.error);
  const gone = [403, 404].includes(failure.status);
  // One failed refresh keeps what is on screen; losing access does not.
  if (gone || !d || !trip.data) {
    const none = failure.is('NO_ITINERARY');
    return (
      <div className='container-app py-10'>
        <EmptyState
          description={
            none
              ? 'Trưởng nhóm cần chốt một phương án trước.'
              : gone
                ? undefined
                : failure.message
          }
          title={
            none
              ? 'Chưa có lịch trình để theo dõi'
              : gone
                ? 'Bạn không còn trong chuyến đi này'
                : 'Chưa tải được lịch trình'
          }
          action={
            none || gone ? (
              <Button asChild variant='outline'>
                <Link
                  href={gone ? ROUTES.TRIPS.LIST : ROUTES.TRIPS.DETAIL(tripId)}
                >
                  {gone ? 'Về danh sách chuyến đi' : 'Về chuyến đi'}
                </Link>
              </Button>
            ) : (
              <Button
                variant='outline'
                onClick={() => {
                  void live.refetch();
                  void trip.refetch();
                }}
              >
                Tải lại
              </Button>
            )
          }
        />
      </div>
    );
  }

  const t = trip.data;
  const ended = d.status === 'ended';
  const ongoing = d.status === 'ongoing';
  const isLeader = t.myRole === 'leader';
  // Before the first day only the Trưởng nhóm may, after a member left (UC-08-0003 1.2).
  const canReport = ongoing || (isLeader && d.status === 'not_started');
  const stops = day?.stops ?? [];
  const nextIdx = isToday ? stops.findIndex(s => !done.has(s.id)) : -1;
  const next = nextIdx >= 0 ? stops[nextIdx] : undefined;
  // Positive = late, negative = early, against the planned start of the next stop.
  const late = next ? now - toMin(next.time) : 0;
  const startsIn = next ? toMin(next.time) - now : 0;
  const pending = d.adjustments.filter(a => a.status === 'pending');
  // Every pending one can be applied, and a link must land on the one it names.
  const shown = d.adjustments.filter(
    (a, i) => i < 3 || a.status === 'pending' || a.id === highlight
  );
  // A linked proposal is lost only once a read made for this opening has succeeded.
  const freshList = live.isFetchedAfterMount && !live.isError;
  const lostLink =
    !!highlight && freshList && !d.adjustments.some(a => a.id === highlight);
  // What a proposal may still change: not left yet, whichever day is on screen.
  const ahead =
    d.todayIndex < 0 && d.status !== 'not_started'
      ? []
      : d.days.flatMap((x, i) =>
          i < d.todayIndex
            ? []
            : x.stops
                .filter(
                  s => i > d.todayIndex || toMin(s.leaveTime ?? s.time) > now
                )
                .map(stop => ({
                  stop,
                  label: `${i === d.todayIndex ? 'Hôm nay' : `Ngày ${i + 1}`} · ${stop.time} · ${stop.placeName}`,
                }))
        );
  const phone = next?.phone;
  // Where the leg to the next stop starts: here, or at the stop before.
  const from = reliable ? here : stops[nextIdx - 1];
  const leg =
    next?.lat !== undefined && from?.lat !== undefined
      ? `Cách ${reliable ? 'bạn' : 'điểm trước'} ${distanceLabel(
          { lat: from.lat, lon: from.lon! },
          { lat: next.lat, lon: next.lon! }
        )} (đường chim bay)`
      : null;
  // Gin sends the whole day after a change, so it can be compared; the demo sends only the rest.
  const dayOf = (a: { date: string }) =>
    isGinTripId(tripId)
      ? d.days.find(x => x.date === a.date)?.stops
      : undefined;
  const touched = new Set(
    pending.flatMap(a => {
      const whole = dayOf(a);
      return whole ? diffStops(whole, a.stops).changes.map(c => c.stopId) : [];
    })
  );
  const proposalsId = 'de-xuat-dieu-chinh';
  const points = stops.map(s => ({
    passed: done.has(s.id),
    x: ((s.mapX ?? 50) / 100) * 320,
    y: ((s.mapY ?? 50) / 100) * 240,
  }));

  return (
    <div className='grid min-h-[calc(100dvh-61px)] grid-rows-[auto_1fr] lg:h-[calc(100dvh-61px)] lg:grid-cols-[1fr_440px] lg:grid-rows-1'>
      <div className='relative h-[40dvh] min-h-72 bg-secondary lg:h-auto'>
        {isGinTripId(tripId) ? (
          <LazyLeafletMap
            underBar
            legs={legs}
            others={myDot}
            stops={mapStops}
            onSelect={setMapPick}
            card={mapPick !== null}
            current={mapPick ?? nextIdx}
          />
        ) : (
          <RouteMap
            key={dayIndex}
            stops={points}
            current={nextIdx}
            className='absolute inset-0'
          />
        )}
        <div className='absolute inset-x-3 top-3 z-10 flex items-center gap-2'>
          <Button
            asChild
            size='icon-lg'
            variant='outline'
            className='rounded-full bg-card shadow-card'
          >
            <Link aria-label='Về chuyến đi' href={ROUTES.TRIPS.DETAIL(tripId)}>
              <ArrowLeftIcon />
            </Link>
          </Button>
          <h1 className='flex h-11 min-w-0 flex-1 items-center gap-2 rounded-full bg-card px-4 text-sm font-semibold shadow-card'>
            <span
              aria-hidden
              className={cn(
                'size-2 shrink-0 rounded-full',
                ongoing ? 'bg-brand' : 'bg-subtle-foreground'
              )}
            />
            <span className='truncate'>
              {ended
                ? 'Đã kết thúc · chỉ xem'
                : ongoing
                  ? `Đang diễn ra · Ngày ${dayIndex + 1}/${d.days.length}`
                  : 'Chưa bắt đầu'}{' '}
              · {t.name}
            </span>
          </h1>
          <Button
            size='icon-lg'
            variant='outline'
            onClick={() => setDialog('settings')}
            className='rounded-full bg-card shadow-card'
            aria-label='Cài đặt theo dõi và xuất lịch trình'
          >
            <SlidersHorizontalIcon />
          </Button>
        </div>
      </div>

      <aside className='flex min-w-0 flex-col bg-background lg:min-h-0 lg:border-l'>
        <div className='flex-1 space-y-5 p-4 lg:overflow-y-auto'>
          {live.isError && (
            <FormAlert>
              Chưa cập nhật được. Đang hiện lịch trình lúc{' '}
              {formatTime(new Date(live.dataUpdatedAt).toISOString())}.{' '}
              <button
                onClick={() => void live.refetch()}
                className='min-h-11 font-bold underline'
              >
                Tải lại
              </button>
            </FormAlert>
          )}
          {isGinTripId(tripId) && stops.length > 0 && hasStraightLine(legs) && (
            <p className='text-xs text-muted-foreground'>
              {STRAIGHT_LINE_NOTE}
            </p>
          )}
          {ended && (
            <p role='status' className='rounded-md bg-secondary p-3 text-sm'>
              Chuyến đi đã kết thúc. Lịch trình chỉ còn xem lại được.
            </p>
          )}

          {next &&
            !byTime &&
            (fix === 'lost' || (here && !reliable)) &&
            notThere !== next.id && (
              <div
                role='status'
                className='rounded-lg bg-warning-tint p-4 text-sm text-warning-text'
              >
                <p>
                  Tín hiệu vị trí chưa đủ tin cậy. Bạn đã đến {next.placeName}{' '}
                  chưa?
                </p>
                <div className='mt-3 flex gap-2'>
                  <Button
                    size='lg'
                    disabled={arrive.isPending}
                    onClick={() => markArrived(next.id)}
                  >
                    Đã đến
                  </Button>
                  <Button
                    size='lg'
                    variant='outline'
                    onClick={() => setNotThere(next.id)}
                  >
                    Chưa đến
                  </Button>
                </div>
              </div>
            )}

          {next && !ended && (
            <section
              aria-label='Điểm tiếp theo'
              className='overflow-hidden rounded-lg border bg-card shadow-card'
            >
              <div className='flex gap-3 p-4'>
                {next.imageUrl && (
                  <span className='relative size-20 shrink-0 overflow-hidden rounded-md'>
                    <Image
                      fill
                      alt=''
                      sizes='80px'
                      src={next.imageUrl}
                      className='object-cover'
                    />
                  </span>
                )}
                <div className='min-w-0 space-y-1'>
                  <h2 className='text-xl leading-tight font-bold text-balance'>
                    {next.placeName}
                  </h2>
                  <p className='text-sm text-muted-foreground'>
                    Điểm tiếp theo · {next.detail}
                  </p>
                  {leg && (
                    <p className='text-sm text-muted-foreground'>{leg}</p>
                  )}
                </div>
              </div>
              <div className='flex items-end justify-between gap-3 border-t bg-secondary/50 px-4 py-3'>
                <div>
                  <p className='text-sm text-muted-foreground'>
                    {startsIn > 0 ? `Còn lại tới ${next.time}` : 'Giờ dự kiến'}
                  </p>
                  <p className='tnum text-2xl font-bold'>
                    {startsIn > 0 ? duration(startsIn) : next.time}
                  </p>
                </div>
                <span
                  className={cn(
                    'shrink-0 rounded-full px-3 py-1.5 text-sm font-semibold',
                    late > 5
                      ? 'bg-warning-tint text-warning-text'
                      : 'bg-primary-tint text-primary-hover'
                  )}
                >
                  {late > 5
                    ? `Đang trễ ${duration(late)}`
                    : late < -5
                      ? `Đang sớm ${duration(-late)}`
                      : 'Đúng giờ'}
                </span>
              </div>
              <div className='flex gap-2 border-t p-4'>
                <Button asChild size='lg' className='flex-1 px-3'>
                  <a
                    target='_blank'
                    href={directions(next)}
                    rel='noopener noreferrer'
                  >
                    <NavigationIcon /> Chỉ đường
                  </a>
                </Button>
                <Button
                  size='lg'
                  variant='outline'
                  className='flex-1 px-3'
                  disabled={arrive.isPending}
                  onClick={() => arrive.mutate(next.id)}
                >
                  <CheckIcon /> Tôi đã đến
                </Button>
                {phone && (
                  <Button asChild size='icon-lg' variant='outline'>
                    <a
                      title='Gọi điện'
                      href={telHref(phone)}
                      aria-label={`Gọi điện cho ${next.placeName}`}
                    >
                      <PhoneIcon />
                    </a>
                  </Button>
                )}
              </div>
              {late > 20 && d.settings.hints && ongoing && (
                <div className='flex items-center gap-3 border-t bg-warning-tint py-2 pr-2 pl-4 text-sm text-warning-text'>
                  <p className='flex-1'>
                    Bạn đang lệch lịch khá nhiều. Tìm phương án khác cho phần
                    còn lại?
                  </p>
                  <Button
                    size='lg'
                    variant='outline'
                    onClick={() => setDialog('report')}
                  >
                    Tìm
                  </Button>
                </div>
              )}
            </section>
          )}

          {isToday && !next && !ended && stops.length > 0 && (
            <p
              role='status'
              className='rounded-lg border bg-card p-4 text-sm shadow-card'
            >
              <strong className='block text-base'>Xong lịch hôm nay</strong>
              Cả {stops.length} điểm của hôm nay đã qua. Nghỉ ngơi nhé!
            </p>
          )}

          {byTime && ongoing && (
            <p className='flex items-center gap-2 text-sm text-muted-foreground'>
              <LocateOffIcon aria-hidden className='size-4 shrink-0' />
              <span className='flex-1'>
                {gps
                  ? 'Trình duyệt đang chặn vị trí nên tiến độ chỉ tính theo giờ. Cho phép vị trí trong cài đặt trình duyệt để bật lại.'
                  : 'GPS đang tắt, tiến độ chỉ tính theo giờ.'}
              </span>
              {!gps && (
                <Button
                  size='lg'
                  variant='link'
                  className='-my-3 h-11'
                  onClick={() => setDialog('settings')}
                >
                  Bật GPS
                </Button>
              )}
            </p>
          )}

          {lostLink && (
            <FormAlert tone='info'>
              Đề xuất trong liên kết này không còn chờ áp dụng. Ở đây chỉ có các
              đề xuất đang chờ và vài đề xuất gần nhất.
            </FormAlert>
          )}

          {shown.length > 0 && (
            <section
              tabIndex={-1}
              id={proposalsId}
              aria-label='Đề xuất điều chỉnh'
              className='scroll-mt-4 space-y-3 outline-none'
            >
              <h3 className='font-bold'>
                Đề xuất điều chỉnh{' '}
                {pending.length > 0 && (
                  <span className='text-warning-text'>
                    · {pending.length} đang chờ
                  </span>
                )}
              </h3>
              {/* What still needs a decision comes first. */}
              {[...pending, ...shown.filter(a => a.status !== 'pending')].map(
                a => (
                  <AdjustmentCard
                    adj={a}
                    key={a.id}
                    tripId={tripId}
                    current={dayOf(a)}
                    isLeader={isLeader && !ended}
                    isMine={a.author.id === me.id}
                    highlighted={a.id === highlight}
                    onSendNew={
                      canReport ? () => setDialog('report') : undefined
                    }
                  />
                )
              )}
            </section>
          )}

          <section aria-label='Lịch trong ngày'>
            <div className='mb-3 flex items-baseline justify-between gap-2'>
              <h3 className='font-bold'>
                {isToday ? 'Hôm nay' : `Ngày ${dayIndex + 1}`} ·{' '}
                {day && formatWeekdayDate(day.date)}
              </h3>
              {isToday && (
                <span className='tnum text-sm text-muted-foreground'>
                  {done.size}/{stops.length} điểm · còn{' '}
                  {stops.length - done.size}
                </span>
              )}
            </div>
            {d.days.length > 1 && (
              <div
                role='tablist'
                aria-label='Ngày'
                className='mb-3 flex gap-1 overflow-x-auto rounded-lg bg-secondary p-1'
              >
                {d.days.map((x, i) => (
                  <button
                    role='tab'
                    key={x.date}
                    aria-selected={i === dayIndex}
                    onClick={() => {
                      setDayPick(i);
                      setMapPick(null);
                    }}
                    className={cn(
                      'min-h-11 flex-1 rounded-md px-3 text-sm font-semibold whitespace-nowrap transition-colors',
                      i === dayIndex
                        ? 'bg-card shadow-card'
                        : 'text-muted-foreground hover:text-foreground'
                    )}
                  >
                    Ngày {i + 1}
                    {i === d.todayIndex && ' · hôm nay'}
                  </button>
                ))}
              </div>
            )}
            {isToday && (
              <div aria-hidden className='mb-4 flex gap-1'>
                {stops.map((s, i) => (
                  <span
                    key={s.id}
                    className={cn(
                      'h-1.5 flex-1 rounded-full',
                      done.has(s.id)
                        ? 'bg-primary'
                        : i === nextIdx
                          ? 'bg-kinetic/60'
                          : 'bg-border'
                    )}
                  />
                ))}
              </div>
            )}
            {stops.length === 0 && (
              <p className='text-sm text-muted-foreground'>
                Ngày này không có điểm nào.
              </p>
            )}
            <ol>
              {stops.map((s, i) => {
                const isDone = done.has(s.id);
                const isNext = i === nextIdx;
                return (
                  <li
                    key={s.id}
                    aria-current={isNext ? 'step' : undefined}
                    className='relative flex gap-3 pb-5 last:pb-0'
                  >
                    <span
                      className={cn(
                        'tnum w-11 shrink-0 pt-0.5 text-sm',
                        isNext ? 'font-bold' : 'text-muted-foreground'
                      )}
                    >
                      {s.time}
                    </span>
                    {i < stops.length - 1 && (
                      <span
                        aria-hidden
                        className='absolute top-7 bottom-0 left-[67px] w-0.5 bg-border'
                      />
                    )}
                    <span
                      className={cn(
                        'relative grid size-6 shrink-0 place-items-center rounded-full border-2 text-xs font-bold',
                        isDone
                          ? 'border-border bg-border text-muted-foreground'
                          : isNext
                            ? 'border-kinetic-hover bg-kinetic-hover text-white'
                            : 'border-primary bg-card text-primary'
                      )}
                    >
                      {s.order}
                    </span>
                    {s.imageUrl && (
                      <span
                        className={cn(
                          'relative size-11 shrink-0 overflow-hidden rounded-md',
                          isDone && 'opacity-60 grayscale'
                        )}
                      >
                        <Image
                          fill
                          alt=''
                          sizes='44px'
                          src={s.imageUrl}
                          className='object-cover'
                        />
                      </span>
                    )}
                    <div className='min-w-0 flex-1'>
                      {/* Passed stops go grey, never struck through: that reads as removed. */}
                      <p
                        className={cn(
                          isDone
                            ? 'font-medium text-muted-foreground'
                            : 'font-semibold'
                        )}
                      >
                        {s.placeName}
                      </p>
                      <p className='text-sm text-muted-foreground'>
                        {isDone
                          ? d.arrived.includes(s.id)
                            ? 'Đã đến'
                            : 'Đã qua'
                          : isNext
                            ? `Tiếp theo · ${s.detail}`
                            : s.detail}
                      </p>
                      {touched.has(s.id) && (
                        <p className='text-sm font-semibold text-warning-text'>
                          Có đề xuất thay đổi
                        </p>
                      )}
                      {s.phone && (
                        <a
                          href={telHref(s.phone)}
                          aria-label={`Gọi ${s.placeName}: ${s.phone}`}
                          className='-ml-2 inline-flex min-h-11 items-center gap-1.5 rounded-md px-2 text-sm font-semibold text-primary hover:bg-secondary'
                        >
                          <PhoneIcon aria-hidden className='size-4' />
                          {s.phone}
                        </a>
                      )}
                    </div>
                  </li>
                );
              })}
            </ol>
          </section>
        </div>

        {canReport && (
          <div className='sticky bottom-0 z-20 flex gap-2 border-t bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]'>
            {pending.length > 0 && (
              <Button
                size='lg'
                variant='outline'
                className='px-3 lg:hidden'
                onClick={() => {
                  const list = document.getElementById(proposalsId);
                  list?.scrollIntoView({ block: 'start' });
                  list?.focus({ preventScroll: true });
                }}
              >
                Xem {pending.length} đề xuất
              </Button>
            )}
            <Button
              size='lg'
              variant='kinetic'
              onClick={() => setDialog('report')}
              className='flex-1 bg-kinetic-hover px-3'
            >
              <TriangleAlertIcon /> Báo trễ, đổi kế hoạch
            </Button>
          </div>
        )}
      </aside>

      <TrackingSettingsDialog
        tripId={tripId}
        settings={d.settings}
        canEnd={isLeader && !ended}
        open={dialog === 'settings'}
        onEnd={() => setDialog('end')}
        onExport={() => setDialog('export')}
        onOpenChange={o => setDialog(o ? 'settings' : null)}
      />
      <ReportDialog
        stops={ahead}
        tripId={tripId}
        planId={d.planId}
        isLeader={isLeader}
        currentStopId={next?.id}
        open={dialog === 'report'}
        canRefit={isLeader && isGinTripId(tripId)}
        days={isGinTripId(tripId) ? d.days : undefined}
        onOpenChange={o => setDialog(o ? 'report' : null)}
        onAltsChange={showing =>
          router.replace(`${live$}/report${showing ? '/alternatives' : ''}`, {
            scroll: false,
          })
        }
      />
      <ExportDialog
        tripId={tripId}
        tripName={t.name}
        open={dialog === 'export'}
        onOpenChange={o =>
          o
            ? setDialog('export')
            : router.replace(`${live$}/settings`, { scroll: false })
        }
      />
      <EndTripDialog
        tripId={tripId}
        status={d.status}
        open={dialog === 'end'}
        onOpenChange={o => (o ? setDialog('end') : setEnding(false))}
      />
    </div>
  );
}
