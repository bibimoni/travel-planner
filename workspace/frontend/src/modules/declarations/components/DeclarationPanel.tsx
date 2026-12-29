'use client';

import type { WalkingRange } from '@/modules/preferences/types';
import type {
  Declaration,
  DeclarationDraftInput,
} from '@/modules/declarations/types';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { SparklesIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { Textarea } from '@/shared/components/ui/textarea';
import { ChoiceChip } from '@/shared/components/ChoiceChip';
import { useTrip } from '@/modules/trips/services/trips.query';
import { formatTime, formatWeekdayDate } from '@/shared/lib/format';
import { useMapPlaces } from '@/modules/assistant-mock/useMapPlaces';
import {
  WALKING_LABEL,
  CONSTRAINT_OPTIONS,
} from '@/modules/declarations/constants';
import { TripDateRangeEditor } from '@/modules/trips/components/workspace/TripDateRangeEditor';
import {
  useMyDeclaration,
  useConfirmDeclaration,
  useSaveDeclarationDraft,
} from '@/modules/declarations/services/declarations.query';

import { DeclarationReview } from './DeclarationReview';
import { GroupDeclarationStatus } from './GroupDeclarationStatus';

export type Step = 'form' | 'review';

// Explicit order: object keys get re-sorted by the lint rules.
const WALKING_ORDER: WalkingRange[] = ['under_1km', 'about_3km', 'over_5km'];

const toInput = (d: Declaration): DeclarationDraftInput => ({
  note: d.note,
  places: d.places,
  shared: d.shared,
  walking: d.walking,
  freeDates: d.freeDates,
  constraints: d.constraints,
  budgetPerDay: d.budgetPerDay,
});

/**
 * Tab "Khai báo" (UC-05-0008 / 0009): fill the form, review what HarmoTrek
 * understood, choose what to share, then confirm or save a draft. A confirmed
 * declaration stays as it is until a new one is confirmed.
 */
const daysBetween = (start?: null | string, end?: null | string) => {
  if (!start) return [];
  const days: string[] = [];
  // Date-only strings parse as UTC, so stepping and formatting stay in UTC.
  const day = new Date(start.slice(0, 10));
  const last = new Date((end || start).slice(0, 10));
  for (; day <= last; day.setUTCDate(day.getUTCDate() + 1))
    days.push(day.toISOString().slice(0, 10));
  return days;
};

/** A half-filled form, kept while the user picks places in Khám phá. */
const unsaved = new Map<string, Partial<DeclarationDraftInput>>();

export function DeclarationPanel({
  tripId,
  readOnly,
  canRemind,
  onStepChange,
  step: stepProp,
}: {
  /** Controlled by the URL (/declare vs /declare/review) when given. */
  step?: Step;
  tripId: string;
  readOnly: boolean;
  canRemind: boolean;
  onStepChange?: (s: Step) => void;
}) {
  const mine = useMyDeclaration(tripId);
  const trip = useTrip(tripId);
  const real = isGinTripId(tripId);
  // Gin stores only place ids; their names come from the map's list.
  const places = useMapPlaces();
  const draft = useSaveDeclarationDraft(tripId);
  const confirm = useConfirmDeclaration(tripId);
  const [ownStep, setOwnStep] = useState<Step>('form');
  const [editing, setEditing] = useState(() => unsaved.has(tripId));
  const [form, setForm] = useState<null | Partial<DeclarationDraftInput>>(
    () => {
      const kept = unsaved.get(tripId) ?? null;
      if (kept) delete kept.places;
      unsaved.delete(tripId);
      return kept;
    }
  );
  const [error, setError] = useState<null | string>(null);
  // Review needs the values just entered; opened directly by URL, show the form.
  const step: Step =
    (stepProp ?? ownStep) === 'review' && form ? 'review' : 'form';
  const setStep = (s: Step) => (onStepChange ? onStepChange(s) : setOwnStep(s));

  if (mine.isPending) return <Skeleton className='h-72 w-full' />;
  if (mine.isError) {
    return (
      <FormAlert>
        Chưa tải được khai báo.{' '}
        <button onClick={() => mine.refetch()} className='font-bold underline'>
          Tải lại
        </button>
      </FormAlert>
    );
  }

  const saved = mine.data;
  // Days come from the trip itself: the mocked overview knows nothing about Gin trips.
  const dates = daysBetween(trip.data?.startDate, trip.data?.endDate);
  const values = { ...toInput(saved), ...form };
  const isConfirmed = saved.status === 'confirmed' && !editing;

  const patch = (p: Partial<DeclarationDraftInput>) =>
    setForm({ ...values, ...p });
  const toggle = <T extends string>(list: T[], v: T) =>
    list.includes(v) ? list.filter(x => x !== v) : [...list, v];

  const goReview = () => {
    // An update may clear the days (UC-05-0009 3.1).
    if (saved.status !== 'confirmed' && !values.freeDates.length)
      return setError('Chọn ít nhất một ngày bạn rảnh.');
    if (values.budgetPerDay !== null && values.budgetPerDay <= 0)
      return setError('Ngân sách mỗi ngày cần lớn hơn 0.');
    setError(null);
    // An untouched draft has no edits yet, and the review only opens with some.
    setForm(values);
    setStep('review');
  };

  const done = (message: string) => {
    toast.success(message);
    setForm(null);
    setEditing(false);
    setStep('form');
  };

  const onConfirm = () =>
    confirm.mutate(values, {
      onSuccess: () => done('Đã xác nhận khai báo.'),
      onError: e => setError(ApiError.from(e).message),
    });

  const onDraft = () =>
    draft.mutate(values, {
      onSuccess: () => done('Đã lưu nháp khai báo.'),
      onError: e => setError(ApiError.from(e).message),
    });

  return (
    <div className='grid items-start gap-6 @4xl:grid-cols-[minmax(0,1fr)_380px]'>
      <section className='rounded-lg border bg-card p-4 shadow-card'>
        <div className='mb-3 flex items-center justify-between gap-2'>
          <h2 className='text-lg font-bold'>Khai báo của bạn</h2>
          <span
            className={cn(
              'rounded-full px-2.5 py-0.5 text-xs font-bold',
              saved.status === 'confirmed'
                ? 'bg-[#DCFCE7] text-[#15803D]'
                : saved.status === 'draft'
                  ? 'bg-warning-tint text-warning-text'
                  : 'bg-secondary text-muted-foreground'
            )}
          >
            {saved.status === 'confirmed'
              ? 'Đã xác nhận'
              : saved.status === 'draft'
                ? 'Nháp'
                : 'Chưa khai báo'}
          </span>
        </div>

        {readOnly ? (
          <>
            <p className='mb-3 text-sm text-muted-foreground'>
              Chuyến đi đã kết thúc nên không khai báo hay sửa được nữa.
            </p>
            <DeclarationReview
              readOnly
              declaration={saved}
              shared={saved.shared}
              onSharedChange={() => {}}
              walkingFollows={isGinTripId(tripId)}
            />
          </>
        ) : isConfirmed ? (
          <>
            <p className='mb-3 text-sm text-muted-foreground'>
              Đã xác nhận lúc{' '}
              {saved.confirmedAt ? formatTime(saved.confirmedAt) : ''}. Bản khai
              này được dùng cho lần gợi ý phương án tiếp theo.
            </p>
            <DeclarationReview
              readOnly
              declaration={saved}
              shared={saved.shared}
              onSharedChange={() => {}}
              walkingFollows={isGinTripId(tripId)}
            />
            <div className='mt-3 flex flex-wrap items-center gap-3'>
              <Button
                variant='outline'
                onClick={() => {
                  setEditing(true);
                  setForm(toInput(saved));
                }}
              >
                Sửa khai báo
              </Button>
              <span className='text-[13px] text-muted-foreground'>
                Chỉnh sửa không ảnh hưởng lịch trình đã chốt.
              </span>
            </div>
          </>
        ) : step === 'review' ? (
          <DeclarationReview
            shared={values.shared}
            walkingFollows={isGinTripId(tripId)}
            declaration={{ ...saved, ...values }}
            onSharedChange={shared => patch({ shared })}
            intro={
              <>
                Kiểm tra lại bản khai và chọn những mục bạn muốn chia sẻ với
                nhóm. Mục nào không chia sẻ thì chỉ bạn xem được. Tìm hiểu thêm
                trong <LegalLink doc='privacy' section='ai-thay-gi' />.
              </>
            }
            actions={
              <>
                <Button onClick={onConfirm} disabled={confirm.isPending}>
                  {confirm.isPending ? 'Đang lưu…' : 'Xác nhận'}
                </Button>
                <Button variant='outline' onClick={() => setStep('form')}>
                  Sửa
                </Button>
                {saved.status !== 'confirmed' && (
                  <Button
                    variant='ghost'
                    onClick={onDraft}
                    disabled={draft.isPending}
                  >
                    Lưu nháp
                  </Button>
                )}
              </>
            }
          />
        ) : (
          <div className='space-y-5'>
            {saved.prefilledFrom?.preferences && (
              <p className='flex items-start gap-2 rounded-md bg-primary-tint-soft px-3 py-2 text-sm text-primary-hover'>
                <SparklesIcon className='mt-0.5 size-4 shrink-0' />
                Đã điền sẵn từ sở thích của bạn
                {saved.prefilledFrom.commandAt
                  ? ` và tin /khai-bao lúc ${formatTime(saved.prefilledFrom.commandAt)}`
                  : ''}
                . Kiểm tra lại cho chuyến đi này.
              </p>
            )}

            <fieldset>
              <legend className='mb-2 text-sm font-semibold'>
                Thời gian rảnh{' '}
                <span className='text-xs font-bold text-kinetic-text'>
                  bắt buộc
                </span>
              </legend>
              <div className='flex flex-wrap gap-2'>
                {dates.length === 0 &&
                  (trip.data &&
                  trip.data.myRole !== 'member' &&
                  !readOnly &&
                  !trip.data.scheduleId ? (
                    <div className='w-full rounded-lg border border-primary/25 bg-primary-tint-soft/60 p-3.5'>
                      <p className='mb-2.5 text-sm font-semibold text-foreground'>
                        Đặt ngày đi và ngày về để mở chọn ngày rảnh
                      </p>
                      <TripDateRangeEditor
                        trip={trip.data}
                        submitLabel='Lưu ngày & tiếp tục'
                      />
                    </div>
                  ) : (
                    <p className='rounded-lg border bg-secondary/50 px-3.5 py-2.5 text-sm text-muted-foreground'>
                      Chuyến đi chưa có ngày đi và ngày về. Chờ Trưởng nhóm hoặc
                      Phó nhóm đặt ngày trước khi chọn ngày rảnh.
                    </p>
                  ))}
                {dates.map(d => (
                  <ChoiceChip
                    key={d}
                    selected={values.freeDates.includes(d)}
                    onToggle={() =>
                      patch({ freeDates: toggle(values.freeDates, d) })
                    }
                  >
                    {formatWeekdayDate(d)}
                  </ChoiceChip>
                ))}
              </div>
            </fieldset>

            <label className='block'>
              <span className='mb-2 block text-sm font-semibold'>
                Ngân sách tối đa mỗi ngày
              </span>
              <span className='flex items-center gap-2'>
                <input
                  inputMode='numeric'
                  placeholder='800.000'
                  className='tnum h-10 w-40 rounded-md border border-input bg-card px-3 outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
                  onChange={e => {
                    const n = Number(e.target.value.replace(/\D/g, ''));
                    patch({ budgetPerDay: n ? n : null });
                  }}
                  value={
                    values.budgetPerDay
                      ? new Intl.NumberFormat('vi-VN').format(
                          values.budgetPerDay
                        )
                      : ''
                  }
                />
                <span className='text-sm text-muted-foreground'>đ / ngày</span>
              </span>
            </label>

            <fieldset>
              <legend className='mb-2 text-sm font-semibold'>
                Mức đi bộ mỗi ngày
              </legend>
              <div
                role='radiogroup'
                className='grid grid-cols-3 gap-1 rounded-md bg-secondary p-1'
              >
                {WALKING_ORDER.map(k => (
                  <button
                    key={k}
                    role='radio'
                    type='button'
                    aria-checked={values.walking === k}
                    onClick={() =>
                      patch({ walking: values.walking === k ? null : k })
                    }
                    className={cn(
                      'rounded py-1.5 text-sm font-semibold transition-colors',
                      values.walking === k
                        ? 'bg-card shadow-card'
                        : 'text-muted-foreground hover:text-foreground'
                    )}
                  >
                    {WALKING_LABEL[k]}
                  </button>
                ))}
              </div>
            </fieldset>

            <fieldset>
              <legend className='mb-2 text-sm font-semibold'>
                Giới hạn khác
              </legend>
              <div className='flex flex-wrap gap-2'>
                {CONSTRAINT_OPTIONS.map(o => (
                  <ChoiceChip
                    key={o.value}
                    selected={values.constraints.includes(o.value)}
                    onToggle={() =>
                      patch({
                        constraints: toggle(values.constraints, o.value),
                      })
                    }
                  >
                    {o.label}
                  </ChoiceChip>
                ))}
              </div>
            </fieldset>

            <fieldset>
              <legend className='mb-2 text-sm font-semibold'>
                Địa điểm đã chọn
              </legend>
              {values.places.length === 0 && (
                <p className='text-sm text-muted-foreground'>
                  Chưa chọn địa điểm nào.
                </p>
              )}
              <ul className='space-y-2'>
                {values.places.map(p => (
                  <li
                    key={p.placeId}
                    className='flex items-center gap-2 rounded-md border p-2 text-sm'
                  >
                    <span className='flex-1 font-semibold'>
                      {places.data?.find(x => x.id === p.placeId)?.name ??
                        p.name}
                    </span>
                    <select
                      value={p.priority}
                      aria-label={`Mức ưu tiên của ${p.name}`}
                      className='rounded border bg-card px-2 py-1 text-sm'
                      onChange={e =>
                        patch({
                          places: values.places.map(x =>
                            x.placeId === p.placeId
                              ? {
                                  ...x,
                                  priority: e.target.value as
                                    'required' | 'preferred',
                                }
                              : x
                          ),
                        })
                      }
                    >
                      <option value='preferred'>Ưu tiên</option>
                      <option value='required'>Bắt buộc</option>
                    </select>
                    <button
                      className='text-sm font-bold text-destructive-text hover:underline'
                      onClick={() =>
                        patch({
                          places: values.places.filter(
                            x => x.placeId !== p.placeId
                          ),
                        })
                      }
                    >
                      Bỏ
                    </button>
                  </li>
                ))}
              </ul>
              <Link
                className='mt-2 inline-block text-sm font-bold text-primary underline'
                href={
                  real ? `${ROUTES.EXPLORE}?trip=${tripId}` : ROUTES.EXPLORE
                }
                onClick={() => {
                  // Keep what was typed; places come back from the server.
                  if (form) unsaved.set(tripId, { ...form, places: undefined });
                }}
              >
                + Chọn thêm địa điểm ở Khám phá
              </Link>
            </fieldset>

            <label className='block'>
              <span className='mb-2 block text-sm font-semibold'>
                Hoặc mô tả thêm bằng lời{' '}
                <span className='font-normal text-muted-foreground'>
                  (không bắt buộc)
                </span>
              </span>
              <Textarea
                rows={2}
                value={values.note}
                onChange={e => patch({ note: e.target.value })}
                placeholder='Ví dụ: chiều thứ 7 mình bận đến 15h'
              />
            </label>

            {error && <FormAlert>{error}</FormAlert>}
            <div className='flex flex-wrap gap-2'>
              <Button onClick={goReview}>Xem lại</Button>
              {saved.status !== 'confirmed' && (
                <Button
                  variant='outline'
                  onClick={onDraft}
                  disabled={draft.isPending}
                >
                  Lưu nháp
                </Button>
              )}
              {editing && (
                <Button
                  variant='ghost'
                  onClick={() => {
                    setEditing(false);
                    setForm(null);
                    setError(null);
                  }}
                >
                  Hủy
                </Button>
              )}
            </div>
          </div>
        )}
      </section>

      <section className='rounded-lg border bg-card p-4 shadow-card'>
        <GroupDeclarationStatus
          tripId={tripId}
          canRemind={canRemind && !readOnly}
        />
      </section>
    </div>
  );
}
