'use client';

import type { ItineraryStop } from '@/modules/plans/types';

import { useMemo, useState, useEffect } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import dynamic from 'next/dynamic';
import { useRouter, usePathname, useSearchParams } from 'next/navigation';
import {
  CheckIcon,
  PhoneIcon,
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
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { usePosition } from '@/modules/tracking/usePosition';
import { useTrip } from '@/modules/trips/services/trips.query';
import { distanceMetres } from '@/modules/assistant-mock/planView';
import { formatTime, formatWeekdayDate } from '@/shared/lib/format';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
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

// Leaflet touches `window` on import.
const LeafletMap = dynamic(() => import('@/shared/components/LeafletMap'), {
  ssr: false,
  loading: () => <Skeleton className='size-full' />,
});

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
    if (!day || !d || !isToday) return new Set<string>();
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
  }, [day, d, isToday, byTime, now]);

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
  const points = stops.map(s => ({
    x: ((s.mapX ?? 50) / 100) * 320,
    y: ((s.mapY ?? 50) / 100) * 240,
  }));

  return (
    <div className='grid min-h-[calc(100dvh-61px)] lg:h-[calc(100dvh-61px)] lg:grid-cols-[1fr_440px]'>
      <div className='relative h-[46dvh] min-h-72 bg-secondary lg:h-auto'>
        {isGinTripId(tripId) ? (
          <div className='absolute inset-0 pt-16'>
            <LeafletMap
              legs={legs}
              onSelect={setMapPick}
              current={mapPick ?? Math.max(0, nextIdx)}
              stops={stops.map(s => ({
                id: s.id,
                lat: s.lat!,
                lon: s.lon!,
                title: s.placeName,
                detail: `${s.time} – ${s.leaveTime}`,
              }))}
            />
          </div>
        ) : (
          <RouteMap
            key={dayIndex}
            stops={points}
            className='absolute inset-0'
            current={Math.max(0, nextIdx)}
          />
        )}
        <div className='absolute inset-x-3 top-3 flex items-center gap-2'>
          <Button
            asChild
            size='icon'
            variant='outline'
            className='rounded-full bg-card shadow-card'
          >
            <Link aria-label='Về chuyến đi' href={ROUTES.TRIPS.DETAIL(tripId)}>
              <ArrowLeftIcon />
            </Link>
          </Button>
          <p className='flex h-10 min-w-0 flex-1 items-center gap-2 rounded-full bg-card px-4 text-sm font-semibold shadow-card'>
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
          </p>
          <Button
            size='icon'
            variant='outline'
            onClick={() => setDialog('settings')}
            className='rounded-full bg-card shadow-card'
            aria-label='Cài đặt theo dõi và xuất lịch trình'
          >
            <SlidersHorizontalIcon />
          </Button>
        </div>
        {byTime && ongoing && (
          <p className='absolute top-18 right-3 max-w-[80%] rounded-md bg-card px-3 py-1.5 text-xs shadow-card'>
            {gps
              ? 'Trình duyệt đang chặn vị trí · tiến độ chỉ tính theo thời gian. Cho phép vị trí trong cài đặt trình duyệt để bật lại.'
              : 'GPS đang tắt · tiến độ chỉ tính theo thời gian'}
            {!gps && (
              <button
                onClick={() => setDialog('settings')}
                className='ml-2 font-bold text-primary underline'
              >
                Bật
              </button>
            )}
          </p>
        )}
      </div>

      <aside className='space-y-4 overflow-y-auto border-l bg-background p-4 pb-28'>
        {live.isError && (
          <FormAlert>
            Chưa cập nhật được. Đang hiện lịch trình lúc{' '}
            {formatTime(new Date(live.dataUpdatedAt).toISOString())}.{' '}
            <button
              className='font-bold underline'
              onClick={() => void live.refetch()}
            >
              Tải lại
            </button>
          </FormAlert>
        )}
        {isGinTripId(tripId) && stops.length > 0 && hasStraightLine(legs) && (
          <p className='text-xs text-muted-foreground'>{STRAIGHT_LINE_NOTE}</p>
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
              className='rounded-md bg-warning-tint p-3 text-sm text-warning-text'
            >
              <p>
                Tín hiệu vị trí chưa đủ tin cậy. Bạn đã đến {next.placeName}{' '}
                chưa?
              </p>
              <div className='mt-2 flex gap-2'>
                <Button
                  size='sm'
                  disabled={arrive.isPending}
                  onClick={() => markArrived(next.id)}
                >
                  Đã đến
                </Button>
                <Button
                  size='sm'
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
            className='overflow-hidden rounded-lg bg-card shadow-card'
          >
            <div className='flex gap-3 p-3'>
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
              <div className='min-w-0'>
                <p className='text-xs font-bold tracking-wide text-kinetic-text uppercase'>
                  Tiếp theo · {next.time}
                </p>
                <h2 className='text-xl leading-tight font-bold'>
                  {next.placeName}
                </h2>
                <p className='text-sm text-muted-foreground'>{next.detail}</p>
              </div>
            </div>
            <div className='flex items-center justify-between gap-3 border-t px-3 py-2.5'>
              <div>
                <p className='text-xs text-muted-foreground'>
                  {startsIn > 0 ? 'Đến giờ dự kiến sau' : 'Giờ dự kiến'}
                </p>
                <p className='tnum text-2xl font-bold'>
                  {startsIn > 0
                    ? `${Math.floor(startsIn / 60)}:${String(startsIn % 60).padStart(2, '0')}`
                    : next.time}
                </p>
              </div>
              <span
                className={cn(
                  'rounded-full px-3 py-1 text-sm font-semibold',
                  late > 5
                    ? 'bg-warning-tint text-warning-text'
                    : 'bg-primary-tint-soft text-primary'
                )}
              >
                {late > 5
                  ? `Bạn đang trễ ${late} phút`
                  : late < -5
                    ? `Bạn đang sớm ${-late} phút`
                    : 'Đúng giờ'}
              </span>
            </div>
            <div className='grid grid-cols-2 gap-2 p-3 pt-0'>
              <Button asChild>
                <a
                  target='_blank'
                  href={directions(next)}
                  rel='noopener noreferrer'
                >
                  <NavigationIcon /> Chỉ đường
                </a>
              </Button>
              {phone ? (
                <Button asChild variant='outline'>
                  <a href={telHref(phone)}>
                    <PhoneIcon /> Gọi điện
                  </a>
                </Button>
              ) : (
                <Button
                  variant='outline'
                  disabled={arrive.isPending}
                  onClick={() => arrive.mutate(next.id)}
                >
                  <CheckIcon /> Tôi đã đến
                </Button>
              )}
              {phone && (
                <Button
                  variant='ghost'
                  className='col-span-2'
                  disabled={arrive.isPending}
                  onClick={() => arrive.mutate(next.id)}
                >
                  <CheckIcon /> Tôi đã đến {next.placeName}
                </Button>
              )}
            </div>
          </section>
        )}

        {isToday && !next && !ended && stops.length > 0 && (
          <p
            role='status'
            className='rounded-lg bg-card p-4 text-sm shadow-card'
          >
            <strong className='block text-base'>Xong lịch hôm nay</strong>
            Cả {stops.length} điểm của hôm nay đã qua. Nghỉ ngơi nhé!
          </p>
        )}

        {late > 20 && d.settings.hints && ongoing && next && (
          <div className='flex items-start gap-2 rounded-md bg-warning-tint p-3 text-sm text-warning-text'>
            <TriangleAlertIcon className='mt-0.5 size-4 shrink-0' />
            <p className='flex-1'>
              Bạn đang lệch lịch khá nhiều. Tìm phương án khác cho phần còn lại?
            </p>
            <button
              className='font-bold underline'
              onClick={() => setDialog('report')}
            >
              Tìm
            </button>
          </div>
        )}

        {lostLink && (
          <FormAlert tone='info'>
            Đề xuất trong liên kết này không còn chờ áp dụng. Ở đây chỉ có các
            đề xuất đang chờ và vài đề xuất gần nhất.
          </FormAlert>
        )}

        {shown.length > 0 ? (
          <section className='space-y-2' aria-label='Đề xuất điều chỉnh'>
            <h3 className='text-sm font-bold'>
              Đề xuất điều chỉnh{' '}
              {pending.length > 0 && (
                <span className='text-warning-text'>
                  · {pending.length} đang chờ
                </span>
              )}
            </h3>
            {shown.map(a => (
              <AdjustmentCard
                adj={a}
                key={a.id}
                tripId={tripId}
                isLeader={isLeader && !ended}
                isMine={a.author.id === me.id}
                highlighted={a.id === highlight}
                onSendNew={() => setDialog('report')}
              />
            ))}
          </section>
        ) : null}

        <section aria-label='Lịch trong ngày'>
          <div className='mb-2 flex items-center justify-between gap-2'>
            <h3 className='font-bold'>
              {isToday ? 'Hôm nay' : `Ngày ${dayIndex + 1}`} ·{' '}
              {day && formatWeekdayDate(day.date)}
            </h3>
            {isToday && (
              <span className='tnum text-sm text-muted-foreground'>
                {done.size}/{stops.length} điểm · còn {stops.length - done.size}
              </span>
            )}
          </div>
          {d.days.length > 1 && (
            <div
              role='tablist'
              aria-label='Ngày'
              className='mb-2 flex gap-1 rounded-md bg-secondary p-1'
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
                    'flex-1 rounded py-1 text-sm font-semibold',
                    i === dayIndex
                      ? 'bg-card shadow-card'
                      : 'text-muted-foreground'
                  )}
                >
                  Ngày {i + 1}
                  {i === d.todayIndex && ' · hôm nay'}
                </button>
              ))}
            </div>
          )}
          {isToday && (
            <div aria-hidden className='mb-3 flex gap-1'>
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
          <ol className='space-y-2'>
            {stops.map((s, i) => {
              const isDone = done.has(s.id);
              const isNext = i === nextIdx;
              return (
                <li key={s.id} className='flex items-center gap-3'>
                  <span className='tnum w-11 shrink-0 text-sm text-muted-foreground'>
                    {s.time}
                  </span>
                  <span
                    className={cn(
                      'grid size-6 shrink-0 place-items-center rounded-full border-2 text-[11px] font-bold',
                      isDone
                        ? 'border-subtle-foreground bg-subtle-foreground text-white'
                        : isNext
                          ? 'border-kinetic bg-kinetic text-white'
                          : 'border-primary text-primary'
                    )}
                  >
                    {s.order}
                  </span>
                  {s.imageUrl && (
                    <span
                      className={cn(
                        'relative size-11 shrink-0 overflow-hidden rounded-md',
                        isDone && 'opacity-60'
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
                  <span className='min-w-0'>
                    <span
                      className={cn(
                        'block truncate font-semibold',
                        isDone && 'text-muted-foreground line-through'
                      )}
                    >
                      {s.placeName}
                    </span>
                    <span className='block truncate text-xs text-muted-foreground'>
                      {isDone
                        ? 'Đã đến'
                        : isNext
                          ? `Tiếp theo · ${s.detail}`
                          : s.detail}
                    </span>
                  </span>
                  {s.phone && (
                    <a
                      href={telHref(s.phone)}
                      aria-label={`Gọi ${s.placeName}: ${s.phone}`}
                      className='ml-auto inline-flex shrink-0 items-center gap-1 rounded-md px-1.5 py-1 text-xs font-semibold text-primary hover:bg-secondary'
                    >
                      <PhoneIcon aria-hidden className='size-3.5' />
                      {s.phone}
                    </a>
                  )}
                </li>
              );
            })}
          </ol>
        </section>
      </aside>

      {canReport && (
        <Button
          size='lg'
          variant='kinetic'
          onClick={() => setDialog('report')}
          className='fixed right-4 bottom-4 z-20 rounded-full shadow-panel'
        >
          <TriangleAlertIcon /> Báo trễ, đổi kế hoạch
        </Button>
      )}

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
        currentStopId={next?.id}
        open={dialog === 'report'}
        canRefit={isLeader && isGinTripId(tripId)}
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
