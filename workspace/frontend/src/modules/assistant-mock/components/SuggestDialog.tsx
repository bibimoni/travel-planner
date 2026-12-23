'use client';

import type { useSuggestFromSolver } from '@/modules/plans/services/plans.query';

import { useState } from 'react';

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
} from '@/modules/declarations/services/declarations.gin';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { useMapPlaces } from '../useMapPlaces';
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

type Form = {
  start: string;
  planCount: number;
  days: null | number;
  budget: null | number;
  places: { id: string; want: 'avoid' | 'visit' }[];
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
        {params.isPending ? (
          <Skeleton className='h-64' />
        ) : (
          <SuggestForm
            tripId={tripId}
            suggest={suggest}
            onAskAI={onAskAI}
            onClose={onClose}
            parameters={params.data}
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
  const places = useMapPlaces();
  const [edits, setEdits] = useState<Partial<Form>>({});
  const known = (field: string) => parameters?.fields?.[field]?.value;

  const days = Math.min(Number(known('days')) || 1, MAX_DAYS);
  const form: Form = {
    days,
    places: [],
    planCount: 1,
    start: String(known('startDate') ?? ''),
    // Members declare a budget for each day; the solver spends one for the whole chuyến đi.
    budget: (Number(known('budgetVnd')) || 0) * (edits.days ?? days) || null,
    ...edits,
  };
  const patch = (next: Partial<Form>) => setEdits({ ...edits, ...next });

  const names = new Map(places.data?.map(p => [p.id, p.name]));
  const choosable = (places.data ?? [])
    .filter(p => !p.base && !form.places.some(chosen => chosen.id === p.id))
    .sort((a, b) => a.name.localeCompare(b.name, 'vi'));
  const failure = ApiError.from(suggest.error);
  const wanted = (want: 'avoid' | 'visit') =>
    form.places.filter(p => p.want === want).map(p => p.id);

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

        <div className='space-y-1.5'>
          <Label htmlFor='suggest-place'>Thêm địa điểm</Label>
          <select
            value=''
            id='suggest-place'
            disabled={!choosable.length}
            className='h-10 w-full rounded-md border border-input bg-card px-3 text-sm'
            onChange={e =>
              patch({
                places: [...form.places, { want: 'visit', id: e.target.value }],
              })
            }
          >
            <option value=''>
              {places.isPending
                ? 'Đang tải địa điểm…'
                : places.isError
                  ? 'Chưa tải được địa điểm'
                  : 'Chọn nơi muốn đến hoặc muốn tránh'}
            </option>
            {choosable.map(p => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
          <ul className='space-y-2'>
            {form.places.map(({ id, want }) => (
              <li
                key={id}
                className='flex items-center gap-2 rounded-md border p-2 text-sm'
              >
                <span className='min-w-0 flex-1 truncate font-semibold'>
                  {names.get(id)}
                </span>
                <select
                  value={want}
                  aria-label={`Đến hay tránh ${names.get(id)}`}
                  className='rounded border bg-card px-2 py-1 text-sm'
                  onChange={e =>
                    patch({
                      places: form.places.map(p =>
                        p.id === id
                          ? { id, want: e.target.value as 'avoid' | 'visit' }
                          : p
                      ),
                    })
                  }
                >
                  <option value='visit'>Phải đến</option>
                  <option value='avoid'>Tránh</option>
                </select>
                <button
                  type='button'
                  aria-label={`Bỏ ${names.get(id)}`}
                  className='text-sm font-bold text-destructive-text hover:underline'
                  onClick={() =>
                    patch({ places: form.places.filter(p => p.id !== id) })
                  }
                >
                  Bỏ
                </button>
              </li>
            ))}
          </ul>
        </div>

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
  const statuses = useQuery({
    queryFn: () => ginStatuses(tripId),
    queryKey: ['trips', tripId, 'declaration-statuses'],
  });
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
