'use client';

import type { Plan } from '../types';
import type { Trip } from '@/modules/trips/types';

import { useState } from 'react';

import { useQuery } from '@tanstack/react-query';

import { Button } from '@/shared/components/ui/button';
import { formatVnd, formatDateRange } from '@/shared/lib/format';
import { FinalizePlanDialog } from '@/modules/plans/components/FinalizePlanDialog';

import { assistantApi } from '../services/assistant.api';

export type TripInForce = Pick<
  Trip,
  'id' | 'myRole' | 'status' | 'archived' | 'scheduleId'
>;

export const usePlan = (tripId: string, planId: string, enabled = true) =>
  useQuery({
    enabled,
    // A place can close at any time, and this is where the plan says so.
    staleTime: 0,
    queryFn: () => assistantApi.getPlan(tripId, planId),
    queryKey: ['trips', tripId, 'assistant-plan', planId],
  });

/** Chốt a kept plan (UC-07-0006): only the Trưởng nhóm, and only until one is chốt. */
export function FinalizePlan({
  plan,
  trip,
}: {
  plan: Plan;
  trip: TripInForce;
}) {
  const [open, setOpen] = useState(false);
  // The list does not say which places closed; the plan itself does.
  const detail = usePlan(trip.id, plan.id, open);
  const allowed =
    trip.myRole === 'leader' &&
    trip.status === 'planning' &&
    !trip.archived &&
    !plan.invalidated;
  // An open dialog stays to show why it was refused, even once chốt is over.
  if (!allowed && !open) return null;

  return (
    <>
      {allowed && (
        <Button size='sm' variant='kinetic' onClick={() => setOpen(true)}>
          Chốt phương án
        </Button>
      )}
      <FinalizePlanDialog
        tripId={trip.id}
        checking={detail.isFetching}
        onClose={() => setOpen(false)}
        invalidPlaces={detail.data?.invalidPlaces?.map(p => p.name)}
        plan={
          open
            ? {
                id: plan.id,
                name: plan.title,
                summary: `${formatDateRange(plan.startDate, plan.endDate)} · ${plan.days.reduce((sum, day) => sum + day.items.length, 0)} điểm · khoảng ${formatVnd(plan.totalCostVnd)}`,
              }
            : null
        }
      />
    </>
  );
}
