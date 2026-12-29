'use client';

import type { PlanDetail } from '@/modules/plans/types';

import Link from 'next/link';
import { CheckIcon, ArrowLeftIcon } from 'lucide-react';
import { useRouter, useSearchParams } from 'next/navigation';

import { cn } from '@/shared/lib/utils';
import { formatVnd } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { RouteMap, type MapRoute } from '@/shared/components/RouteMap';
import {
  useKeptPlans,
  usePlanDetail,
} from '@/modules/plans/services/plans.query';

import { CompareDays } from './CompareDays';

const COLORS = ['#0B72B9', '#B45309'] as const;
const pts = (d?: PlanDetail['days'][number]) =>
  (d?.stops ?? []).map(s => ({
    x: ((s.mapX ?? 50) / 100) * 320,
    y: ((s.mapY ?? 50) / 100) * 240,
  }));

type Row = {
  a?: number;
  b?: number;
  label: string;
  lowerBetter?: boolean;
  fmt: (n: number) => string;
};

const planName = ({ label, title }: PlanDetail['plan']) =>
  label ? `Phương án ${label}` : title;

/**
 * Compare two kept plans (UC-07-0005): metrics side by side with the better
 * value marked in text, places only one plan has, and both routes on one map
 * with a colour and a text label each. Different day counts are shown as is.
 */
export function ComparePage({
  planA,
  tripId,
}: {
  tripId: string;
  /** Left plan from the path (/plans/:planId/compare). */
  planA?: string;
}) {
  const router = useRouter();
  const sp = useSearchParams();
  const plans = useKeptPlans(tripId);
  const a = sp.get('a') ?? planA ?? plans.data?.[0]?.id;
  const b = sp.get('b') ?? plans.data?.find(p => p.id !== a)?.id;
  const da = usePlanDetail(tripId, a);
  const db = usePlanDetail(tripId, b);

  const back = (
    <Link
      href={ROUTES.TRIPS.TAB(tripId, 'itinerary')}
      className='mb-4 inline-flex items-center gap-1.5 text-sm font-bold text-primary hover:underline'
    >
      <ArrowLeftIcon className='size-4' /> Về chuyến đi
    </Link>
  );

  // Not isPending: with fewer than two plans there is nothing to load for one side.
  if (plans.isPending || da.isLoading || db.isLoading)
    return (
      <div className='container-app py-6'>
        <Skeleton className='h-72' />
      </div>
    );
  if (plans.isError)
    return (
      <div className='container-app py-6'>
        {back}
        <EmptyState
          title='Chưa tải được phương án đã giữ'
          action={
            <Button variant='outline' onClick={() => plans.refetch()}>
              Tải lại
            </Button>
          }
        />
      </div>
    );
  if (plans.data.length >= 2 && (!da.data || !db.data))
    return (
      <div className='container-app py-6'>
        {back}
        <EmptyState
          title='Phương án không còn khả dụng'
          description='Một trong hai phương án vừa bị xóa. Hãy chọn lại từ danh sách đã giữ.'
        />
      </div>
    );
  if (plans.data.length < 2 || !da.data || !db.data) {
    return (
      <div className='container-app py-6'>
        {back}
        <EmptyState
          title='Cần ít nhất hai phương án để so sánh'
          description='Giữ thêm một phương án từ Gợi ý phương án rồi quay lại.'
        />
      </div>
    );
  }

  const A = da.data,
    B = db.data;
  const set = (d: PlanDetail) =>
    new Set(d.days.flatMap(x => x.stops).map(s => s.placeName));
  const sa = set(A),
    sb = set(B);
  const onlyA = [...sa].filter(x => !sb.has(x)),
    onlyB = [...sb].filter(x => !sa.has(x));
  const same = sa.size === sb.size && onlyA.length === 0;

  const all: Row[] = [
    {
      fmt: n => `${n}%`,
      a: A.plan.fitScore,
      b: B.plan.fitScore,
      label: 'Hợp ý nhóm',
    },
    // The server lists the same members, in the same order, for every plan.
    ...A.memberFit.map(({ user, score }) => ({
      a: score ?? undefined,
      fmt: (n: number) => `${n}%`,
      label: `Hợp ý ${user.fullName}`,
      b:
        B.memberFit.find(other => other.user.id === user.id)?.score ??
        undefined,
    })),
    {
      label: 'Số ngày',
      a: A.plan.dayCount,
      b: B.plan.dayCount,
      fmt: n => `${n} ngày`,
    },
    { fmt: String, label: 'Số điểm', a: A.plan.stopCount, b: B.plan.stopCount },
    {
      label: 'Đi bộ',
      lowerBetter: true,
      a: A.plan.walkingKm,
      b: B.plan.walkingKm,
      fmt: n => `${n} km`,
    },
    {
      a: A.totalCost,
      b: B.totalCost,
      fmt: formatVnd,
      lowerBetter: true,
      label: 'Chi phí mỗi người',
    },
  ];
  const rows = all.flatMap(({ a, b, ...row }) =>
    a === undefined || b === undefined ? [] : [{ ...row, a, b }]
  );
  // Gin sends real coordinates, not positions on the drawn map.
  const drawn = A.days.some(x => x.stops.some(s => s.mapX !== undefined));
  const better = (r: (typeof rows)[number], side: 'a' | 'b') =>
    r.a !== r.b &&
    r.label !== 'Số ngày' &&
    r.label !== 'Số điểm' &&
    (side === 'a') === (r.lowerBetter ? r.a < r.b : r.a > r.b);

  const maxDays = Math.max(A.days.length, B.days.length);
  const routes: MapRoute[] = [
    {
      color: COLORS[0],
      stops: pts(A.days[0]),
      label: planName(A.plan),
    },
    {
      dashed: true,
      color: COLORS[1],
      stops: pts(B.days[0]),
      label: planName(B.plan),
    },
  ];
  const label = (d: PlanDetail) =>
    d.plan.label ? `${d.plan.label} · ${d.plan.title}` : d.plan.title;
  const setSide = (side: 'a' | 'b', id: string) =>
    router.replace(
      ROUTES.TRIPS.COMPARE(
        tripId,
        side === 'a' ? id : A.plan.id,
        side === 'b' ? id : B.plan.id
      )
    );

  return (
    <div className='container-app py-6'>
      {back}
      <h1 className='text-2xl font-bold tracking-[-0.02em]'>
        {planName(A.plan)} hay {planName(B.plan)}?
      </h1>
      <p className='mt-1 text-sm text-muted-foreground'>
        So sánh chỉ để tham khảo, nhóm quyết định phương án nào được chốt.
      </p>

      <div className='mt-4 grid grid-cols-2 gap-3'>
        {(
          [
            ['a', A],
            ['b', B],
          ] as const
        ).map(([side, d], i) => (
          <label key={side} className='block text-sm'>
            <span className='mb-1 flex items-center gap-2 font-bold'>
              <span
                aria-hidden
                className='size-3 rounded-full'
                style={{ background: COLORS[i] }}
              />{' '}
              {i === 0 ? 'Bên trái' : 'Bên phải'}
            </span>
            <select
              value={d.plan.id}
              onChange={e => setSide(side, e.target.value)}
              className='h-10 w-full rounded-md border border-input bg-card px-2'
            >
              {plans.data.map(p => (
                <option
                  key={p.id}
                  value={p.id}
                  disabled={p.id === (side === 'a' ? B : A).plan.id}
                >
                  {p.label ? `Phương án ${p.label} · ${p.title}` : p.title}
                </option>
              ))}
            </select>
          </label>
        ))}
      </div>

      <table className='tnum mt-4 w-full overflow-hidden rounded-lg bg-card text-sm shadow-card'>
        <caption className='sr-only'>So sánh hai phương án</caption>
        <thead>
          <tr className='border-b text-left'>
            <th className='p-3' />
            <th className='p-3'>{label(A)}</th>
            <th className='p-3'>{label(B)}</th>
          </tr>
        </thead>
        <tbody className='divide-y'>
          {rows.map(r => (
            <tr key={r.label}>
              <th scope='row' className='p-3 text-left font-semibold'>
                {r.label}
              </th>
              {(['a', 'b'] as const).map(side => (
                <td
                  key={side}
                  className={cn(
                    'p-3',
                    better(r, side) && 'font-bold text-[#15803D]'
                  )}
                >
                  {r.fmt(r[side])}
                  {better(r, side) && (
                    <span className='ml-2 inline-flex items-center gap-0.5 text-xs'>
                      <CheckIcon className='size-3.5' /> Tốt hơn
                    </span>
                  )}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {A.plan.dayCount !== B.plan.dayCount && (
        <p className='mt-2 text-xs text-muted-foreground'>
          Hai phương án có số ngày khác nhau ({A.plan.dayCount} và{' '}
          {B.plan.dayCount} ngày) nên số điểm và chi phí không so sát từng ngày
          được.
        </p>
      )}

      <section className='mt-6 grid gap-6 lg:grid-cols-[1fr_380px]'>
        <div className='space-y-3'>
          <h2 className='font-bold'>Địa điểm khác nhau</h2>
          {same ? (
            <p className='text-sm text-muted-foreground'>
              Hai phương án có cùng các địa điểm, chỉ khác thứ tự hoặc giờ.
            </p>
          ) : (
            <div className='grid gap-3 sm:grid-cols-2'>
              {(
                [
                  [A, onlyA],
                  [B, onlyB],
                ] as const
              ).map(([d, only]) => (
                <div
                  key={d.plan.id}
                  className='rounded-lg bg-card p-3 shadow-card'
                >
                  <p className='mb-1 text-sm font-bold'>
                    Chỉ có ở {planName(d.plan)}
                  </p>
                  {only.length ? (
                    <ul className='list-inside list-disc text-sm'>
                      {only.map(x => (
                        <li key={x}>{x}</li>
                      ))}
                    </ul>
                  ) : (
                    <p className='text-sm text-muted-foreground'>
                      Không có điểm riêng
                    </p>
                  )}
                </div>
              ))}
            </div>
          )}
          {drawn && maxDays > 1 && (
            <p className='text-xs text-muted-foreground'>
              Bản đồ chỉ hiện ngày 1 của mỗi phương án.
            </p>
          )}
        </div>
        {drawn && (
          <div>
            <div className='relative aspect-[4/3] overflow-hidden rounded-lg border bg-card shadow-card'>
              <RouteMap routes={routes} />
            </div>
            <ul className='mt-2 flex gap-4 text-xs font-semibold'>
              {routes.map((r, i) => (
                <li key={r.label} className='flex items-center gap-1.5'>
                  <span
                    aria-hidden
                    className='inline-block h-0.5 w-6'
                    style={{
                      background: r.color,
                      borderTop: i ? `2px dashed ${r.color}` : undefined,
                    }}
                  />
                  {r.label}
                  {i ? ' (nét đứt)' : ' (nét liền)'}
                </li>
              ))}
            </ul>
          </div>
        )}
      </section>
      {!drawn && (
        <CompareDays
          plans={[A, B]}
          tripId={tripId}
          colors={COLORS}
          names={[planName(A.plan), planName(B.plan)]}
        />
      )}
      <div className='mt-6 flex gap-2'>
        <Button asChild variant='outline'>
          <Link href={ROUTES.TRIPS.PLAN(tripId, A.plan.id)}>
            Chi tiết {A.plan.label || A.plan.title}
          </Link>
        </Button>
        <Button asChild variant='outline'>
          <Link href={ROUTES.TRIPS.PLAN(tripId, B.plan.id)}>
            Chi tiết {B.plan.label || B.plan.title}
          </Link>
        </Button>
      </div>
    </div>
  );
}
