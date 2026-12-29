'use client';

import type { Plan, AssistantSuggestions } from '../types';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { LockIcon, SparklesIcon } from 'lucide-react';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { ApiError } from '@/shared/lib/api';
import { formatVnd } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Label } from '@/shared/components/ui/label';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogContent,
} from '@/shared/components/ui/dialog';

import { RemovePlanButton } from './RemovePlanButton';
import { SuggestionHistory } from './SuggestionHistory';
import { assistantApi } from '../services/assistant.api';
import { useRefreshSuggestions } from '../services/suggestions.refresh';
import { usePlan, FinalizePlan, type TripInForce } from './FinalizePlan';

const keptKey = (tripId: string) => ['trips', tripId, 'kept-plans'] as const;

export const useAssistantKeptPlans = (tripId: string, enabled: boolean) =>
  useQuery({
    enabled,
    queryKey: keptKey(tripId),
    queryFn: async () => (await assistantApi.keptPlans(tripId)).plans,
  });

export const useKeepAssistantPlan = (tripId: string) => {
  const client = useQueryClient();
  const refresh = useRefreshSuggestions(tripId);
  return async (id: string, name: string) => {
    try {
      const plan = await assistantApi.keep(tripId, id, name);
      client.setQueryData<Plan[]>(keptKey(tripId), items => [
        plan,
        ...(items ?? []).filter(item => item.id !== plan.id),
      ]);
      const detail = ['trips', tripId, 'assistant-plan', id];
      // Gin sends the fit and the cost per person with the detail only.
      client.setQueryData<Plan>(detail, old => old && { ...old, ...plan });
      void client.invalidateQueries({ queryKey: detail });
      void client.invalidateQueries({ queryKey: keptKey(tripId) });
      toast.success('Đã giữ phương án.');
      return plan;
    } catch (reason) {
      const error = ApiError.from(reason);
      toast.error(error.message);
      // Refused as mất hiệu lực: what is on screen is older than the change.
      if (error.code === 'PLAN_INVALID') void refresh();
    }
  };
};

function PlanSummary({
  plan,
  trip,
  onKeep,
  number,
  heading,
}: {
  plan: Plan;
  heading: string;
  number?: number;
  trip: TripInForce;
  onKeep?: (name: string) => Promise<void>;
}) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);
  const stops = plan.days.reduce((sum, day) => sum + day.items.length, 0);
  const canKeep =
    Boolean(onKeep) && plan.status === 'suggested' && !plan.invalidated;

  const keep = async (value: string) => {
    setBusy(true);
    try {
      await onKeep?.(value);
      setOpen(false);
    } finally {
      setBusy(false);
    }
  };

  return (
    <li className='rounded-md border bg-card p-3'>
      <div className='flex items-start justify-between gap-2'>
        <p className='font-bold'>{heading}</p>
        {plan.status === 'kept' && (
          <span className='flex flex-wrap justify-end gap-1 text-xs font-semibold'>
            {plan.id === trip.scheduleId && (
              <span className='shrink-0 rounded-full bg-primary px-2.5 py-0.5 text-white'>
                Đang có hiệu lực
              </span>
            )}
            <span className='shrink-0 rounded-full bg-primary-tint px-2.5 py-0.5 text-primary'>
              {plan.keptByName ? `Giữ bởi ${plan.keptByName}` : 'Đã giữ'}
            </span>
          </span>
        )}
      </div>
      {plan.invalidated && (
        <p className='text-xs font-semibold text-destructive-text'>
          Phương án đã cũ do thông tin nhóm thay đổi
        </p>
      )}
      <p className='tnum text-xs text-muted-foreground'>
        {plan.days.length} ngày · {stops} điểm · khoảng{' '}
        {formatVnd(plan.totalCostVnd)}
      </p>
      <div className='mt-2 flex flex-wrap gap-2'>
        <Button asChild size='sm' variant='outline'>
          <Link
            href={`${ROUTES.TRIPS.PLAN(plan.tripId, plan.id)}${number ? `?n=${number}` : ''}`}
          >
            Xem chi tiết
          </Link>
        </Button>
        {canKeep && (
          <Button size='sm' onClick={() => setOpen(true)}>
            Giữ phương án
          </Button>
        )}
        {plan.status === 'kept' && <FinalizePlan plan={plan} trip={trip} />}
        {plan.status === 'kept' && <RemovePlanButton plan={plan} trip={trip} />}
      </div>

      <Dialog open={open} onOpenChange={o => !o && setOpen(false)}>
        <DialogContent>
          <DialogTitle>Giữ phương án</DialogTitle>
          <div className='space-y-1.5'>
            <Label htmlFor={`keep-name-${plan.id}`}>Tên phương án</Label>
            <Input
              value={name}
              id={`keep-name-${plan.id}`}
              onChange={event => setName(event.target.value)}
              placeholder='Ví dụ: Phương án đi biển (để trống để tự đặt tên)'
            />
          </div>
          <DialogFooter>
            <Button variant='outline' onClick={() => setOpen(false)}>
              Đóng
            </Button>
            <Button disabled={busy} onClick={() => void keep(name.trim())}>
              {busy ? 'Đang giữ…' : 'Giữ cho cả nhóm'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </li>
  );
}

/** What the whole nhóm follows, for every member (UC-07-0006). */
function PlanInForce({
  tripId,
  adjusted,
  scheduleId,
}: {
  tripId: string;
  adjusted: boolean;
  scheduleId: string;
}) {
  const plan = usePlan(tripId, scheduleId);
  return (
    <section
      aria-label='Lịch trình đang có hiệu lực'
      className='flex flex-wrap items-center justify-between gap-3 rounded-lg border border-primary bg-primary-tint-soft p-3'
    >
      <div className='min-w-0'>
        <h2 className='text-xs font-semibold text-primary'>
          Lịch trình đang có hiệu lực
        </h2>
        <p className='font-bold'>{plan.data?.title}</p>
        {adjusted && (
          <p className='text-xs text-muted-foreground'>
            Đã điều chỉnh so với phương án được chốt
          </p>
        )}
      </div>
      <Button asChild size='sm'>
        <Link href={ROUTES.TRIPS.LIVE(tripId)}>Xem lịch trình</Link>
      </Button>
    </section>
  );
}

export function AssistantPlanResults({
  trip,
  onHide,
  result,
  readOnly,
  onSuggest,
  onPlanKept,
  suggestBlocker,
}: {
  trip: TripInForce;
  readOnly: boolean;
  onHide: () => void;
  onSuggest: () => void;
  /** Why no one can ask for a gợi ý yet. */
  suggestBlocker?: null | string;
  onPlanKept: (plan: Plan) => void;
  result: null | AssistantSuggestions;
}) {
  const { scheduleId, id: tripId } = trip;
  const kept = useAssistantKeptPlans(tripId, true);
  const keepPlan = useKeepAssistantPlan(tripId);
  // More than one plan of a round can be kept (UC-07-0002 3.2).
  const offered = result?.plans
    .map((plan, i) => ({ plan, number: i + 1 }))
    .filter(({ plan }) => !kept.data?.some(item => item.id === plan.id));

  const keep = async (id: string, name: string) => {
    const plan = await keepPlan(id, name);
    if (plan) onPlanKept(plan);
  };

  return (
    <div className='space-y-5'>
      {scheduleId && (
        <PlanInForce
          tripId={tripId}
          scheduleId={scheduleId}
          adjusted={
            !!kept.data && !kept.data.some(plan => plan.id === scheduleId)
          }
        />
      )}
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <h2 className='text-lg font-bold'>
          Phương án đã giữ{kept.data && ` · ${kept.data.length}`}
        </h2>
        <div className='flex gap-2'>
          {(kept.data?.length ?? 0) >= 2 && (
            <Button asChild size='sm' variant='outline'>
              <Link href={ROUTES.TRIPS.COMPARE(tripId)}>So sánh</Link>
            </Button>
          )}
          <Button
            size='sm'
            variant='outline'
            onClick={onSuggest}
            title={suggestBlocker ?? undefined}
            disabled={readOnly || !!suggestBlocker}
            className='border-private/40 bg-private-tint text-private hover:bg-private-tint/70'
          >
            <SparklesIcon /> Gợi ý phương án
          </Button>
        </div>
      </div>
      {!!offered?.length && (
        <section
          aria-label='Gợi ý cho riêng bạn'
          className='space-y-3 rounded-lg border border-private/40 bg-private-tint p-3'
        >
          <div className='flex items-center justify-between gap-2'>
            <h3 className='flex items-center gap-1.5 font-bold text-private'>
              <LockIcon className='size-4' /> Gợi ý cho riêng bạn ·{' '}
              {offered.length} phương án
            </h3>
            <Button size='xs' variant='ghost' onClick={onHide}>
              Ẩn
            </Button>
          </div>
          <p className='text-xs text-muted-foreground'>
            Các phương án đã được kiểm tra lại giờ mở cửa và thời gian di
            chuyển. Chỉ phương án bạn giữ mới hiện với cả nhóm.
          </p>
          <ul className='space-y-2'>
            {offered.map(({ plan, number }) => (
              <PlanSummary
                plan={plan}
                trip={trip}
                key={plan.id}
                number={number}
                heading={plan.title || `Phương án ${number}`}
                onKeep={readOnly ? undefined : name => keep(plan.id, name)}
              />
            ))}
          </ul>
        </section>
      )}
      {kept.isPending ? (
        <Skeleton className='h-20' />
      ) : kept.isError ? (
        <FormAlert>
          Chưa tải được phương án đã giữ.{' '}
          <button
            className='font-bold underline'
            onClick={() => void kept.refetch()}
          >
            Tải lại
          </button>
        </FormAlert>
      ) : kept.data.length ? (
        <ul className='space-y-2'>
          {kept.data.map(plan => (
            <PlanSummary
              plan={plan}
              trip={trip}
              key={plan.id}
              heading={plan.title || 'Phương án'}
            />
          ))}
        </ul>
      ) : (
        <EmptyState title='Chưa có phương án nào được giữ' />
      )}
      <SuggestionHistory
        tripId={tripId}
        shown={result?.plans.map(plan => plan.id) ?? []}
      />
    </div>
  );
}
