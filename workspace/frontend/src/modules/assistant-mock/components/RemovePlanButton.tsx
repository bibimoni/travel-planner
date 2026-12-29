'use client';

import type { Plan } from '../types';
import type { TripInForce } from './FinalizePlan';

import { useState } from 'react';

import { toast } from 'sonner';
import { Trash2Icon } from 'lucide-react';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { Button } from '@/shared/components/ui/button';
import { useMe } from '@/modules/auth/services/auth.query';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';

import { assistantApi } from '../services/assistant.api';

/**
 * UC-07-0003: the person who kept a plan, or a Trưởng/Phó nhóm, takes it off the
 * list. The server says why when it refuses, for one a chốt plan.
 */
export function RemovePlanButton({
  plan,
  trip,
  onRemoved,
}: {
  plan: Plan;
  trip: TripInForce;
  onRemoved?: () => void;
}) {
  const me = useMe().data;
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const remove = useMutation({
    mutationFn: () => assistantApi.removePlan(trip.id, plan.id),
    onSuccess: () => {
      toast.success('Đã xóa phương án.');
      onRemoved?.();
    },
    // Someone else may have deleted or chốt it first: reload either way.
    onSettled: () => {
      setOpen(false);
      void client.invalidateQueries({ queryKey: ['trips', trip.id] });
    },
  });

  const allowed =
    !trip.archived &&
    trip.status !== 'ended' &&
    (trip.myRole !== 'member' || (!!me && plan.keptBy === me.id));
  if (!allowed) return null;

  return (
    <>
      <Button
        size='sm'
        variant='outline'
        onClick={() => setOpen(true)}
        className='text-destructive-text'
      >
        <Trash2Icon /> Xóa phương án
      </Button>
      <ConfirmDialog
        destructive
        open={open}
        onOpenChange={setOpen}
        title='Xóa phương án?'
        pending={remove.isPending}
        confirmLabel='Xóa phương án'
        onConfirm={() => remove.mutate()}
      >
        <p>
          “{plan.title || 'Phương án'}” sẽ bị xóa khỏi danh sách phương án đã
          giữ của nhóm. Lịch trình đang áp dụng không bị ảnh hưởng.
        </p>
      </ConfirmDialog>
    </>
  );
}
