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

import { assistantApi } from '../services/assistant.api';

const keptKey = (tripId: string) => ['trips', tripId, 'kept-plans'] as const;

export const useAssistantKeptPlans = (tripId: string, enabled: boolean) =>
  useQuery({
    enabled,
    queryKey: keptKey(tripId),
    queryFn: async () => (await assistantApi.keptPlans(tripId)).plans,
  });

export const useKeepAssistantPlan = (tripId: string) => {
  const client = useQueryClient();
  return async (id: string, name: string) => {
    try {
      const plan = await assistantApi.keep(tripId, id, name);
      client.setQueryData<Plan[]>(keptKey(tripId), items => [
        plan,
        ...(items ?? []).filter(item => item.id !== plan.id),
      ]);
      client.setQueryData(['trips', tripId, 'assistant-plan', id], plan);
      void client.invalidateQueries({ queryKey: keptKey(tripId) });
      toast.success('Đã giữ phương án cho chuyến đi.');
      return plan;
    } catch (reason) {
      toast.error(ApiError.from(reason).message);
    }
  };
};

function PlanSummary({
  plan,
  onKeep,
  number,
  heading,
}: {
  plan: Plan;
  heading: string;
  number?: number;
  onKeep?: (name: string) => Promise<void>;
}) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);
  const stops = plan.days.reduce((sum, day) => sum + day.items.length, 0);
  const canKeep = Boolean(onKeep) && plan.status === 'suggested';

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
          <span className='shrink-0 rounded-full bg-primary-tint px-2.5 py-0.5 text-xs font-semibold text-primary'>
            {plan.keptByName ? `Giữ bởi ${plan.keptByName}` : 'Đã giữ'}
          </span>
        )}
      </div>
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
      </div>

      <Dialog open={open} onOpenChange={o => !o && setOpen(false)}>
        <DialogContent>
          <DialogTitle>Giữ phương án</DialogTitle>
          <div className='space-y-1.5'>
            <Label htmlFor={`keep-name-${plan.id}`}>Tên phương án</Label>
            <Input
              value={name}
              id={`keep-name-${plan.id}`}
              placeholder='Để trống để dùng “Phương án N”'
              onChange={event => setName(event.target.value)}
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

export function AssistantPlanResults({
  tripId,
  result,
  readOnly,
  onSuggest,
  onPlanKept,
}: {
  tripId: string;
  readOnly: boolean;
  onSuggest: () => void;
  onPlanKept: (plan: Plan) => void;
  result: null | AssistantSuggestions;
}) {
  const kept = useAssistantKeptPlans(tripId, true);
  const keepPlan = useKeepAssistantPlan(tripId);
  // Keeping one settles the round: the other suggestions are dropped.
  const settled = result?.plans.some(plan =>
    kept.data?.some(item => item.id === plan.id)
  );

  const keep = async (id: string, name: string) => {
    const plan = await keepPlan(id, name);
    if (plan) onPlanKept(plan);
  };

  return (
    <div className='space-y-5'>
      <div className='flex items-center justify-between gap-2'>
        <h2 className='text-lg font-bold'>
          Phương án đã giữ{kept.data && ` · ${kept.data.length}`}
        </h2>
        <Button
          size='sm'
          variant='outline'
          disabled={readOnly}
          onClick={onSuggest}
          className='border-private/40 bg-private-tint text-private hover:bg-private-tint/70'
        >
          <SparklesIcon /> Gợi ý phương án
        </Button>
      </div>
      {result && !settled && (
        <section
          aria-label='Gợi ý cho riêng bạn'
          className='space-y-3 rounded-lg border border-private/40 bg-private-tint p-3'
        >
          <div className='flex items-center justify-between gap-2'>
            <h3 className='flex items-center gap-1.5 font-bold text-private'>
              <LockIcon className='size-4' /> Gợi ý cho riêng bạn ·{' '}
              {result.plans.length} phương án
            </h3>
          </div>
          <p className='text-xs text-muted-foreground'>
            Các phương án đã được kiểm tra lại giờ mở cửa và thời gian di
            chuyển. Chỉ phương án bạn giữ mới hiện với cả nhóm.
          </p>
          <ul className='space-y-2'>
            {result.plans.map((plan, i) => (
              <PlanSummary
                key={plan.id}
                number={i + 1}
                heading={plan.title || `Phương án ${i + 1}`}
                plan={kept.data?.find(item => item.id === plan.id) ?? plan}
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
              key={plan.id}
              heading={plan.title || 'Phương án'}
            />
          ))}
        </ul>
      ) : (
        <EmptyState title='Chưa có phương án nào được giữ' />
      )}
    </div>
  );
}
