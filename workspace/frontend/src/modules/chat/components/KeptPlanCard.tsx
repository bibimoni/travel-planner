'use client';

import Link from 'next/link';

import { formatVnd } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { distanceMetres } from '@/modules/assistant-mock/planView';
import { useAssistantKeptPlans } from '@/modules/assistant-mock/components/AssistantPlanResults';

/**
 * The server announces a kept plan as plain text; this shows the plan it refers
 * to, or says it is gone once deleted (UC-07-0003).
 */
export function KeptPlanCard({
  planId,
  tripId,
  fallback,
}: {
  planId: string;
  tripId: string;
  fallback: React.ReactNode;
}) {
  const plans = useAssistantKeptPlans(tripId, true).data;
  const plan = plans?.find(p => p.id === planId);
  if (!plan)
    return (
      <>
        {fallback}
        {plans && (
          <p className='text-center text-xs text-muted-foreground'>
            Phương án này không còn.
          </p>
        )}
      </>
    );

  const metres = plan.days.reduce(
    (total, day) =>
      total +
      day.items.reduce(
        (sum, item, i) =>
          i ? sum + distanceMetres(day.items[i - 1]!, item) : sum,
        0
      ),
    0
  );
  const stops = plan.days.reduce((sum, day) => sum + day.items.length, 0);

  return (
    <div className='max-w-xl space-y-1.5'>
      <p className='text-xs text-muted-foreground'>
        {plan.keptByName && (
          <strong className='text-primary'>@{plan.keptByName} </strong>
        )}
        đã giữ một phương án
      </p>
      <div className='space-y-2 rounded-xl border bg-card p-3 shadow-card'>
        <p className='font-bold'>{plan.title}</p>
        <p className='tnum text-xs text-muted-foreground'>
          {plan.days.length} ngày · {stops} điểm ·{' '}
          {(metres / 1000).toFixed(1).replace('.', ',')} km giữa các điểm · ~
          {formatVnd(plan.totalCostVnd)}
        </p>
        <Button asChild size='sm'>
          <Link href={ROUTES.TRIPS.PLAN(tripId, plan.id)}>Xem chi tiết</Link>
        </Button>
      </div>
    </div>
  );
}
