'use client';

import type { GroupRole, TripStatus } from '@/shared/types/domain';
import type {
  KeptPlan,
  ItineraryStop,
  PlanSuggestion,
} from '@/modules/plans/types';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import {
  LockIcon,
  SparklesIcon,
  ArrowRightIcon,
  ArrowLeftRightIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { formatVnd, formatWeekdayDate } from '@/shared/lib/format';
import { PlaceDetailDialog } from '@/modules/places/components/PlaceDetailDialog';
import { FinalizePlanDialog } from '@/modules/plans/components/FinalizePlanDialog';
import {
  useItinerary,
  useKeptPlans,
} from '@/modules/plans/services/plans.query';

import {
  KeepPlanDialog,
  DeletePlanDialog,
  SuggestPlansDialog,
} from './PlanDialogs';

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
        'hover-lift rounded-lg border-2 bg-card p-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring',
        active
          ? 'border-primary shadow-card'
          : 'border-transparent shadow-card hover:border-input'
      )}
    >
      <p className='flex items-center gap-1.5 font-bold'>
        Phương án {plan.label}
        {plan.finalized && (
          <span className='rounded-full bg-kinetic-tint px-1.5 py-0.5 text-[10px] font-bold text-kinetic-text'>
            Đang áp dụng
          </span>
        )}
      </p>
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

/** Tab "Lịch trình": private suggestions, kept plans, and the selected plan by day. */
export function ItineraryTab(
  props: PlanProps & {
    meId: string;
    role: GroupRole;
    readOnly: boolean;
    /** "Gợi ý phương án" dialog, also opened from the progress card. */
    suggesting: boolean;
    tripStatus: TripStatus;
    onOpenDeclare: () => void;
    /** Why no one can ask for a gợi ý yet. */
    suggestBlocker: null | string;
    suggestions: null | PlanSuggestion[];
    onSuggestingChange: (open: boolean) => void;
    onSuggestions: (s: null | PlanSuggestion[]) => void;
  }
) {
  const v = usePlanView(props);
  const { suggesting, onSuggestingChange: setSuggesting } = props;
  const [keeping, setKeeping] = useState<null | PlanSuggestion>(null);
  const [deleting, setDeleting] = useState<null | KeptPlan>(null);
  const [finalizing, setFinalizing] = useState<null | KeptPlan>(null);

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
  const sel = v.selected;
  const canDelete =
    !!sel &&
    !sel.finalized &&
    !props.readOnly &&
    (sel.keptBy.id === props.meId || props.role !== 'member');
  const canFinalize =
    !!sel &&
    props.role === 'leader' &&
    props.tripStatus === 'planning' &&
    !props.readOnly;

  return (
    <div className='space-y-5'>
      <div className='flex items-center justify-between gap-2'>
        <h2 className='text-lg font-bold'>Phương án đã giữ · {list.length}</h2>
        <Button
          size='sm'
          variant='outline'
          onClick={() => setSuggesting(true)}
          disabled={props.readOnly || !!props.suggestBlocker}
          className='border-private/40 bg-private-tint text-private hover:bg-private-tint/70'
          title={
            props.readOnly
              ? 'Chuyến đi đã kết thúc'
              : (props.suggestBlocker ?? undefined)
          }
        >
          <SparklesIcon /> Gợi ý phương án
        </Button>
      </div>

      {props.suggestions && (
        <section
          aria-label='Gợi ý cho riêng bạn'
          className='space-y-3 rounded-lg border border-private/40 bg-private-tint p-3'
        >
          <div className='flex items-center justify-between gap-2'>
            <h3 className='flex items-center gap-1.5 font-bold text-private'>
              <LockIcon className='size-4' /> Gợi ý cho riêng bạn ·{' '}
              {props.suggestions.length} phương án
            </h3>
            <button
              onClick={() => props.onSuggestions(null)}
              className='text-xs font-bold text-private hover:underline'
            >
              Ẩn
            </button>
          </div>
          <p className='text-xs text-muted-foreground'>
            Các phương án đã được kiểm tra lại giờ mở cửa, quãng đường và thời
            gian di chuyển. Chỉ phương án bạn giữ mới hiện với cả nhóm.
          </p>
          <ul className='space-y-2'>
            {props.suggestions.map((s, i) => (
              <li key={s.id} className='rounded-md border bg-card p-3'>
                <div className='flex items-start justify-between gap-2'>
                  <p className='font-bold'>
                    Gợi ý {i + 1} · {s.title}
                  </p>
                  <span className='tnum shrink-0 text-sm font-bold text-primary'>
                    Hợp ý {s.fitScore}%
                  </span>
                </div>
                <p className='tnum text-xs text-muted-foreground'>
                  {s.dayCount} ngày · {s.stopCount} điểm · {s.walkingKm} km đi
                  bộ · ~{formatVnd(s.costPerPerson)}/người
                </p>
                <div className='mt-2 flex flex-wrap gap-2'>
                  <Button asChild size='xs' variant='outline'>
                    <Link href={ROUTES.TRIPS.PLAN(props.tripId, s.id)}>
                      Xem chi tiết
                    </Link>
                  </Button>
                  <Button
                    size='xs'
                    onClick={() => setKeeping(s)}
                    disabled={s.kept || props.readOnly}
                  >
                    {s.kept ? 'Đã giữ' : 'Giữ phương án'}
                  </Button>
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}

      {list.length === 0 ? (
        <EmptyState
          title='Chưa có phương án nào được giữ'
          description='Mỗi người khai báo yêu cầu cá nhân ở tab Khai báo, rồi bấm Gợi ý phương án.'
        />
      ) : (
        <>
          <div className='grid grid-cols-2 gap-3'>
            {list.map(p => (
              <PlanCard
                plan={p}
                key={p.id}
                active={p.id === sel?.id}
                onClick={() => {
                  v.onSelectPlan(p.id);
                  v.setDay(0);
                }}
              />
            ))}
          </div>

          {sel && (
            <div className='flex flex-wrap items-center gap-2'>
              <Button asChild size='sm' variant='outline'>
                <Link href={ROUTES.TRIPS.PLAN(props.tripId, sel.id)}>
                  Mở chi tiết
                </Link>
              </Button>
              {canFinalize && (
                <Button
                  size='sm'
                  variant='kinetic'
                  onClick={() => setFinalizing(sel)}
                >
                  Chốt phương án
                </Button>
              )}
              {canDelete && (
                <Button
                  size='sm'
                  variant='ghost'
                  onClick={() => setDeleting(sel)}
                  className='text-destructive-text'
                >
                  Xóa
                </Button>
              )}
            </div>
          )}

          {v.itinerary.isPending ? (
            <Loading />
          ) : v.current ? (
            <section>
              <div className='mb-3 flex items-center justify-between gap-2'>
                <h3 className='font-bold'>
                  {formatWeekdayDate(v.current.date)} · Phương án {sel?.label}
                </h3>
                {sel && (
                  <span className='tnum text-xs text-muted-foreground'>
                    {sel.walkingKm} km · ~{formatVnd(sel.costPerPerson)}/người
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
            asChild
            variant='outline'
            aria-disabled={list.length < 2}
            className={cn(
              'w-full',
              list.length < 2 && 'pointer-events-none opacity-50'
            )}
          >
            <Link
              tabIndex={list.length < 2 ? -1 : 0}
              href={ROUTES.TRIPS.COMPARE(
                props.tripId,
                list[0]?.id,
                list[1]?.id
              )}
            >
              So sánh{' '}
              {list.length >= 2
                ? `Phương án ${list[0]!.label} và ${list[1]!.label}`
                : 'hai phương án'}{' '}
              <ArrowRightIcon />
            </Link>
          </Button>
        </>
      )}

      <SuggestPlansDialog
        open={suggesting}
        tripId={props.tripId}
        onOpenChange={setSuggesting}
        onResult={props.onSuggestions}
        onOpenDeclare={props.onOpenDeclare}
      />
      <KeepPlanDialog
        suggestion={keeping}
        tripId={props.tripId}
        onClose={() => setKeeping(null)}
        onKept={id =>
          props.onSuggestions(
            props.suggestions!.map(s =>
              s.id === id ? { ...s, kept: true } : s
            )
          )
        }
      />
      <DeletePlanDialog
        plan={deleting}
        tripId={props.tripId}
        onClose={() => setDeleting(null)}
      />
      <FinalizePlanDialog
        tripId={props.tripId}
        onClose={() => setFinalizing(null)}
        plan={
          finalizing && {
            id: finalizing.id,
            name: `Phương án ${finalizing.label} · ${finalizing.title}`,
            summary: `${finalizing.dayCount} ngày · ${finalizing.stopCount} điểm · ${finalizing.walkingKm} km đi bộ · ~${formatVnd(finalizing.costPerPerson)}/người · hợp ý ${finalizing.fitScore}%`,
          }
        }
      />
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

/** Tab "Bản đồ" (frames p2-02/03): pick a kept plan, its route and stops. */
export function MapTab(props: PlanProps) {
  const v = usePlanView(props);
  const [pick, setPick] = useState(0);
  const [place, setPlace] = useState<null | string>(null);
  if (v.plans.isPending || v.itinerary.isPending) return <Loading />;
  if (!v.selected || !v.current)
    return (
      <EmptyState
        title='Chưa có lịch trình để hiển thị'
        description='Giữ một phương án để xem tuyến đi trên bản đồ.'
      />
    );

  const list = v.plans.data ?? [];
  const sel = v.selected;
  const stops = v.current.stops;
  const idx = Math.min(pick, stops.length - 1);
  const at = stops[idx]!;
  const points = stops.map(s => ({
    x: ((s.mapX ?? 50) / 100) * 320,
    y: ((s.mapY ?? 50) / 100) * 240,
  }));
  const other = list.find(p => p.id !== sel.id);

  return (
    <div className='space-y-3'>
      <div className='flex flex-wrap items-center gap-2'>
        {list.map(p => (
          <button
            key={p.id}
            type='button'
            aria-pressed={p.id === sel.id}
            onClick={() => {
              v.onSelectPlan(p.id);
              v.setDay(0);
              setPick(0);
            }}
            className={cn(
              'flex h-9 items-center gap-2 rounded-full border px-3.5 text-sm font-semibold transition-colors',
              p.id === sel.id
                ? 'border-primary bg-primary-tint-soft text-primary'
                : 'border-input bg-card hover:border-primary'
            )}
          >
            <span
              aria-hidden
              className={cn(
                'size-2 rounded-full',
                p.id === sel.id ? 'bg-primary' : 'bg-[#0F766E]'
              )}
            />
            Phương án {p.label}
          </button>
        ))}
        {other && (
          <Button asChild size='sm' variant='outline' className='ml-auto'>
            <Link href={ROUTES.TRIPS.COMPARE(props.tripId, sel.id, other.id)}>
              <ArrowLeftRightIcon /> So sánh phương án
            </Link>
          </Button>
        )}
      </div>

      <div className='relative aspect-[16/10] max-h-[560px] w-full overflow-hidden rounded-lg border bg-card shadow-card'>
        <RouteMap
          current={idx}
          stops={points}
          key={`${sel.id}-${v.day}`}
          className='absolute inset-0 size-full'
        />
        <div className='absolute inset-x-3 bottom-3 flex items-center gap-3 rounded-lg bg-card p-3 shadow-panel'>
          {at.imageUrl && (
            <span className='relative size-12 shrink-0 overflow-hidden rounded-md'>
              <Image
                fill
                alt=''
                sizes='48px'
                src={at.imageUrl}
                className='object-cover'
              />
            </span>
          )}
          <div className='min-w-0 flex-1'>
            <p className='truncate font-bold'>
              {at.order}. {at.placeName} · {at.time}
            </p>
            <p className='truncate text-sm text-muted-foreground'>
              {at.detail}
            </p>
          </div>
          {at.placeId && (
            <Button
              size='sm'
              variant='outline'
              onClick={() => setPlace(at.placeId!)}
            >
              Chi tiết
            </Button>
          )}
        </div>
      </div>
      <p className='flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground'>
        <span className='flex items-center gap-1.5'>
          <span className='h-0.5 w-5 bg-primary' /> Tuyến Phương án {sel.label}
        </span>
        <span className='flex items-center gap-1.5'>
          <span className='h-0.5 w-5 border-t-2 border-dashed border-input' />{' '}
          Đường tàu
        </span>
      </p>

      <section className='rounded-lg border bg-card p-4 shadow-card'>
        <div className='mb-3 flex flex-wrap items-center justify-between gap-2'>
          <h3 className='font-bold'>
            {formatWeekdayDate(v.current.date)} · Phương án {sel.label}
          </h3>
          <span className='tnum text-xs text-muted-foreground'>
            {stops.length} điểm · {stops[0]?.time} – {stops.at(-1)?.time} ·{' '}
            {sel.walkingKm} km đi bộ
          </span>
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
                onClick={() => {
                  v.setDay(i);
                  setPick(0);
                }}
                className={cn(
                  'flex-1 rounded py-1 text-sm font-semibold',
                  i === v.day ? 'bg-card shadow-card' : 'text-muted-foreground'
                )}
              >
                Ngày {i + 1}
              </button>
            ))}
          </div>
        )}
        <ul
          aria-label='Các điểm'
          className='grid gap-2 @xl:grid-cols-2 @4xl:grid-cols-4'
        >
          {stops.map((s, i) => (
            <li key={s.id}>
              <button
                type='button'
                aria-pressed={i === idx}
                onClick={() => setPick(i)}
                className={cn(
                  'flex w-full items-center gap-2.5 rounded-md border p-2 text-left transition-colors',
                  i === idx
                    ? 'border-kinetic bg-kinetic-tint'
                    : 'border-border bg-card hover:border-primary'
                )}
              >
                <span
                  className={cn(
                    'grid size-6 shrink-0 place-items-center rounded-full text-[11px] font-bold text-white',
                    i === idx ? 'bg-kinetic' : 'bg-primary'
                  )}
                >
                  {s.order}
                </span>
                {s.imageUrl && (
                  <span className='relative size-9 shrink-0 overflow-hidden rounded'>
                    <Image
                      fill
                      alt=''
                      sizes='36px'
                      src={s.imageUrl}
                      className='object-cover'
                    />
                  </span>
                )}
                <span className='min-w-0'>
                  <span className='block truncate text-sm font-semibold'>
                    {s.placeName}
                  </span>
                  <span className='block truncate text-xs text-muted-foreground'>
                    {s.time} · {s.detail}
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
      </section>
      <PlaceDetailDialog
        placeId={place}
        tripId={props.tripId}
        onClose={() => setPlace(null)}
      />
    </div>
  );
}
