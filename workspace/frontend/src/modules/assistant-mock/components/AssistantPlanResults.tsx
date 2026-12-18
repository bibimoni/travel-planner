'use client';

import type { Plan, AssistantSuggestions } from '../types';

import { toast } from 'sonner';
import { LockIcon, SparklesIcon } from 'lucide-react';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { ApiError } from '@/shared/lib/api';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { formatVnd, formatDateRange } from '@/shared/lib/format';

import { PlanCard } from './PlanCard';
import { AssistantMarkdown } from './AssistantMarkdown';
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

function PlanPreview({
  plan,
  onKeep,
}: {
  plan: Plan;
  onKeep?: (name: string) => Promise<void>;
}) {
  return (
    <details className='rounded-md border bg-card p-3'>
      <summary className='cursor-pointer text-sm font-semibold'>
        {plan.title}
        <span className='ml-2 text-xs font-normal text-muted-foreground'>
          {formatDateRange(plan.startDate, plan.endDate)} ·{' '}
          {formatVnd(plan.totalCostVnd)}
          {plan.status === 'kept' &&
            (plan.keptByName ? ` · Giữ bởi ${plan.keptByName}` : ' · Đã giữ')}
        </span>
      </summary>
      <div className='mt-3'>
        <PlanCard plan={plan} onKeep={onKeep} />
      </div>
    </details>
  );
}

export function AssistantPlanResults({
  tripId,
  result,
  readOnly,
  onSuggest,
  onPlanKept,
  onHideResult,
}: {
  tripId: string;
  readOnly: boolean;
  onSuggest: () => void;
  onHideResult: () => void;
  onPlanKept: (plan: Plan) => void;
  result: null | AssistantSuggestions;
}) {
  const kept = useAssistantKeptPlans(tripId, true);
  const keepPlan = useKeepAssistantPlan(tripId);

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
      {result && (
        <section
          aria-label='Gợi ý cho riêng bạn'
          className='space-y-3 rounded-lg border border-private/40 bg-private-tint p-3'
        >
          <div className='flex items-center justify-between gap-2'>
            <h3 className='flex items-center gap-1.5 font-bold text-private'>
              <LockIcon className='size-4' /> Gợi ý cho riêng bạn ·{' '}
              {result.plans.length} phương án
            </h3>
            <button
              onClick={onHideResult}
              className='text-xs font-bold text-private hover:underline'
            >
              Ẩn
            </button>
          </div>
          {result.answer && (
            <div className='text-sm break-words'>
              <AssistantMarkdown text={result.answer} />
            </div>
          )}
          {result.plans.map(plan => (
            <PlanPreview
              key={plan.id}
              plan={kept.data?.find(item => item.id === plan.id) ?? plan}
              onKeep={readOnly ? undefined : name => keep(plan.id, name)}
            />
          ))}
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
        <div className='space-y-2'>
          {kept.data.map(plan => (
            <PlanPreview plan={plan} key={plan.id} />
          ))}
        </div>
      ) : (
        <EmptyState title='Chưa có phương án nào được giữ' />
      )}
    </div>
  );
}
