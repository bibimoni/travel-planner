'use client';

import type { PlanParameters } from '../types';
import type { useSuggestFromSolver } from '@/modules/plans/services/plans.query';

import { useState } from 'react';

import Link from 'next/link';
import { useQuery } from '@tanstack/react-query';
import { LockIcon, Loader2Icon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { formatNumber } from '@/shared/lib/format';
import { Input } from '@/shared/components/ui/input';
import { Label } from '@/shared/components/ui/label';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { useMe } from '@/modules/auth/services/auth.query';
import { useTripMembers } from '@/modules/trips/services/trips.query';
import {
  fromWire,
  ginStatuses,
  type WireStatuses,
} from '@/modules/declarations/services/declarations.gin';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { assistantApi } from '../services/assistant.api';
import { CurrentPlanParameters } from './CurrentPlanParameters';

/** The server refuses more than these (plans.max_days, plans.max_plan_count). */
const MAX_DAYS = 7;
const MAX_PLAN_COUNT = 3;

const FIELD_LABELS = [
  ['startDate', 'Ngày bắt đầu'],
  ['days', 'Số ngày'],
  ['budgetVnd', 'Ngân sách'],
] as const;

const placeRow = 'flex items-center gap-2 rounded-md border p-2 text-sm';

type Form = {
  start: string;
  planCount: number;
  days: null | number;
  budget: null | number;
  /** For this suggestion only; a place left out keeps its declared level. */
  wants: Record<string, '' | 'avoid' | 'visit'>;
};

const useStatuses = (tripId: string) =>
  useQuery({
    queryFn: () => ginStatuses(tripId),
    queryKey: ['trips', tripId, 'declaration-statuses'],
  });

/**
 * The parameters name every declared place, also the private ones of others.
 * Keep the places this person may read, at the level they may read them.
 */
const readablePlaces = (
  parameters: PlanParameters,
  statuses?: WireStatuses
): PlanParameters => {
  const all = [
    ...(parameters.requiredPlaces ?? []),
    ...(parameters.preferredPlaces ?? []),
  ];
  const readable = (key: 'requiredPlaceIds' | 'preferredPlaceIds') => {
    const ids = new Set(
      statuses?.members.flatMap(m =>
        m.status === 'confirmed' ? (m.declaration?.[key] ?? []) : []
      )
    );
    return all.filter(
      (p, i) =>
        ids.has(p.placeId) && all.findIndex(x => x.placeId === p.placeId) === i
    );
  };
  return {
    ...parameters,
    requiredPlaces: readable('requiredPlaceIds'),
    preferredPlaces: readable('preferredPlaceIds'),
  };
};

/** Plan without the AI: days, budget and places go straight to the solver (UC-07-0001). */
export function SuggestDialog({
  tripId,
  suggest,
  onAskAI,
  onClose,
}: {
  tripId: string;
  onAskAI: () => void;
  onClose: () => void;
  suggest: ReturnType<typeof useSuggestFromSolver>;
}) {
  const params = useQuery({
    queryKey: ['trips', tripId, 'plan-parameters'],
    queryFn: () => assistantApi.planParameters(tripId),
  });
  const statuses = useStatuses(tripId);

  return (
    <Dialog open onOpenChange={open => !open && onClose()}>
      <DialogContent className='max-h-[92dvh] overflow-y-auto sm:max-w-xl'>
        <DialogHeader>
          <DialogTitle>Gợi ý phương án</DialogTitle>
          <DialogDescription>
            <LockIcon aria-hidden className='mr-1 inline size-3.5' />
            Kết quả chỉ bạn thấy cho tới khi bạn giữ phương án.
          </DialogDescription>
        </DialogHeader>
        {params.isPending || statuses.isPending ? (
          <Skeleton className='h-64' />
        ) : (
          <SuggestForm
            tripId={tripId}
            suggest={suggest}
            onAskAI={onAskAI}
            onClose={onClose}
            parameters={
              params.data && readablePlaces(params.data, statuses.data)
            }
          />
        )}
      </DialogContent>
    </Dialog>
  );
}

function SuggestForm({
  tripId,
  suggest,
  onAskAI,
  onClose,
  parameters,
}: Parameters<typeof SuggestDialog>[0] & {
  /** Undefined when they could not be read: the form then starts empty. */
  parameters?: Awaited<ReturnType<typeof assistantApi.planParameters>>;
}) {
  const [edits, setEdits] = useState<Partial<Form>>({});
  const known = (field: string) => parameters?.fields?.[field]?.value;

  const days = Math.min(Number(known('days')) || 1, MAX_DAYS);
  const form: Form = {
    days,
    wants: {},
    planCount: 1,
    start: String(known('startDate') ?? ''),
    // Members declare a budget for each day; the solver spends one for the whole chuyến đi.
    budget: (Number(known('budgetVnd')) || 0) * (edits.days ?? days) || null,
    ...edits,
  };
  const patch = (next: Partial<Form>) => setEdits({ ...edits, ...next });

  const required = parameters?.requiredPlaces ?? [];
  // One member may require a place another only prefers.
  const preferred = (parameters?.preferredPlaces ?? []).filter(
    p => !required.some(must => must.placeId === p.placeId)
  );
  const failure = ApiError.from(suggest.error);
  const wanted = (want: 'avoid' | 'visit') =>
    preferred.filter(p => form.wants[p.placeId] === want).map(p => p.placeId);

  return (
    <form
      className='space-y-4'
      onSubmit={event => {
        event.preventDefault();
        if (!form.days || !form.budget) return;
        suggest.mutate({
          days: form.days,
          avoid: wanted('avoid'),
          budgetVnd: form.budget,
          planCount: form.planCount,
          mustVisit: wanted('visit'),
          startDate: form.start || undefined,
        });
      }}
    >
      <fieldset className='space-y-4' disabled={suggest.isPending}>
        <div className='grid gap-3 sm:grid-cols-2'>
          <div className='space-y-1.5'>
            <Label htmlFor='suggest-start'>Ngày bắt đầu</Label>
            <Input
              type='date'
              id='suggest-start'
              value={form.start}
              onChange={e => patch({ start: e.target.value })}
            />
          </div>
          <div className='space-y-1.5'>
            <Label htmlFor='suggest-days'>Số ngày</Label>
            <Input
              min={1}
              required
              type='number'
              max={MAX_DAYS}
              id='suggest-days'
              value={form.days ?? ''}
              onChange={e => patch({ days: Number(e.target.value) || null })}
            />
          </div>
        </div>
        <div className='space-y-1.5'>
          <Label htmlFor='suggest-budget'>
            Ngân sách mỗi người cho cả chuyến đi (đ)
          </Label>
          <Input
            required
            id='suggest-budget'
            inputMode='numeric'
            placeholder='1.500.000'
            value={form.budget ? formatNumber(form.budget) : ''}
            onChange={e =>
              patch({
                budget: Number(e.target.value.replace(/\D/g, '')) || null,
              })
            }
          />
        </div>

        {parameters && (
          <section
            className='space-y-1.5'
            aria-labelledby='suggest-places-title'
          >
            <div className='flex flex-wrap items-baseline justify-between gap-2'>
              <h3
                id='suggest-places-title'
                className='text-sm leading-none font-medium'
              >
                Địa điểm trong khai báo
              </h3>
              <Link
                href={`/trips/${tripId}/declare`}
                className='text-sm font-bold text-primary hover:underline'
              >
                Sửa khai báo
              </Link>
            </div>
            {required.length + preferred.length === 0 ? (
              <p className='text-sm text-muted-foreground'>
                Chưa có địa điểm nào được chọn trong khai báo.
              </p>
            ) : (
              <ul className='space-y-2'>
                {required.map(p => (
                  <li key={p.placeId} className={placeRow}>
                    <span className='min-w-0 flex-1 font-semibold'>
                      {p.name}
                    </span>
                    <span className='rounded-full bg-primary-tint px-2.5 py-0.5 text-xs font-semibold text-primary-hover'>
                      Bắt buộc
                    </span>
                  </li>
                ))}
                {preferred.map(p => (
                  <li key={p.placeId} className={placeRow}>
                    <span className='min-w-0 flex-1 font-semibold'>
                      {p.name}
                    </span>
                    <select
                      value={form.wants[p.placeId] ?? ''}
                      className='rounded border bg-card px-2 py-1 text-sm'
                      aria-label={`Mức ưu tiên của ${p.name} trong lần gợi ý này`}
                      onChange={e => {
                        const want = e.target.value as Form['wants'][string];
                        patch({ wants: { ...form.wants, [p.placeId]: want } });
                      }}
                    >
                      <option value=''>Ưu tiên</option>
                      <option value='visit'>Bắt buộc lần này</option>
                      <option value='avoid'>Bỏ qua lần này</option>
                    </select>
                  </li>
                ))}
              </ul>
            )}
          </section>
        )}

        <fieldset className='flex items-center gap-2'>
          <legend className='mb-1.5 text-sm font-semibold'>
            Số phương án muốn nhận
          </legend>
          {Array.from({ length: MAX_PLAN_COUNT }, (_, i) => i + 1).map(n => (
            <Button
              key={n}
              size='sm'
              type='button'
              aria-pressed={n === form.planCount}
              onClick={() => patch({ planCount: n })}
              variant={n === form.planCount ? 'default' : 'outline'}
            >
              {n}
            </Button>
          ))}
        </fieldset>
      </fieldset>

      {parameters && (
        <details>
          <summary className='cursor-pointer text-sm font-semibold'>
            Khai báo của nhóm được tính cùng
          </summary>
          <div className='mt-3'>
            <DeclaredParameters tripId={tripId} parameters={parameters} />
          </div>
        </details>
      )}

      <p className='text-sm text-muted-foreground'>
        Muốn mô tả bằng lời?{' '}
        <button
          type='button'
          onClick={onAskAI}
          className='font-bold text-primary hover:underline'
        >
          Hỏi HarmoTrek AI
        </button>
      </p>

      {suggest.isPending && (
        <p
          role='status'
          className='flex items-center gap-2 text-sm font-semibold'
        >
          <Loader2Icon className='size-4 animate-spin text-primary' />
          Đang xếp lịch, có thể mất đến một phút. Bạn đóng cửa sổ này cũng được.
        </p>
      )}
      {suggest.error && (
        <FormAlert>
          {failure.message}
          {FIELD_LABELS.flatMap(([field, label]) =>
            failure.details[field] ? (
              <span key={field} className='block'>
                {label}: {failure.details[field].join(', ').toLowerCase()}.
              </span>
            ) : (
              []
            )
          )}
        </FormAlert>
      )}
      <DialogFooter>
        <Button type='button' variant='outline' onClick={onClose}>
          Đóng
        </Button>
        <Button type='submit' disabled={suggest.isPending}>
          {suggest.isPending ? 'Đang xếp lịch…' : 'Gợi ý phương án'}
        </Button>
      </DialogFooter>
    </form>
  );
}

function DeclaredParameters({
  tripId,
  parameters,
}: {
  tripId: string;
  parameters: Awaited<ReturnType<typeof assistantApi.planParameters>>;
}) {
  const me = useMe();
  const members = useTripMembers(tripId);
  const statuses = useStatuses(tripId);
  return (
    <CurrentPlanParameters
      viewerId={me.data?.id}
      parameters={parameters}
      avatars={Object.fromEntries(
        (members.data ?? []).map(m => [
          m.user.id,
          m.user.avatarUrl ?? undefined,
        ])
      )}
      declarations={
        statuses.data &&
        Object.fromEntries(
          statuses.data.members.map(m => [
            m.userId,
            m.declaration && fromWire(m.declaration),
          ])
        )
      }
    />
  );
}
