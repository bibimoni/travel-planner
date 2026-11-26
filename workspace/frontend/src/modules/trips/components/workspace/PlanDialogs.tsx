'use client';

import type {
  KeptPlan,
  PlanSuggestion,
  SuggestionResult,
} from '@/modules/plans/types';

import { useRef, useState, useEffect } from 'react';

import { toast } from 'sonner';
import { LockIcon, Loader2Icon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { formatVnd } from '@/shared/lib/format';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { Textarea } from '@/shared/components/ui/textarea';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';
import {
  useKeepPlan,
  useDeletePlan,
  useFinalizePlan,
  useSuggestPlans,
  useSuggestionParams,
} from '@/modules/plans/services/plans.query';

const STATUS = {
  confirmed: 'Đã xác nhận',
  draft: 'Nháp, chưa tính',
  none: 'Chưa khai, chưa tính',
};
const STAGES = [
  'Đọc yêu cầu của nhóm',
  'Chọn địa điểm phù hợp',
  'Xếp lịch và kiểm tra giờ mở cửa',
  'Kiểm tra độc lập từng phương án',
];

type SuggestProps = {
  open: boolean;
  tripId: string;
  onOpenDeclare: () => void;
  onOpenChange: (o: boolean) => void;
  onResult: (items: PlanSuggestion[]) => void;
};

/**
 * "Gợi ý phương án" (UC-07-0001, frame sg-params / sg-run). Shows what will be
 * used (only fields people shared), runs with a visible stage, can be
 * cancelled, and explains when nothing feasible exists.
 */
export function SuggestPlansDialog({
  open,
  tripId,
  onResult,
  onOpenChange,
  onOpenDeclare,
}: SuggestProps) {
  const params = useSuggestionParams(tripId, open);
  const suggest = useSuggestPlans(tripId);
  const [extra, setExtra] = useState('');
  const [notify, setNotify] = useState(false);
  const [stage, setStage] = useState(0);
  const [failure, setFailure] = useState<null | string>(null);
  const cancelled = useRef(false);

  // Long runs show which stage they are in (NFR-12).
  useEffect(() => {
    if (!suggest.isPending) return;
    const t = setInterval(
      () => setStage(s => Math.min(s + 1, STAGES.length - 1)),
      700
    );
    return () => clearInterval(t);
  }, [suggest.isPending]);

  const run = () => {
    cancelled.current = false;
    setFailure(null);
    setStage(0);
    suggest.mutate(
      { notifyGroup: notify, extra: extra.trim() || undefined },
      {
        onError: e =>
          !cancelled.current && setFailure(ApiError.from(e).message),
        onSuccess: (r: SuggestionResult) => {
          if (cancelled.current) return;
          if (!r.suggestions.length)
            return setFailure(
              r.explanation ?? 'Không lập được phương án khả thi.'
            );
          onResult(r.suggestions);
          onOpenChange(false);
        },
      }
    );
  };

  const me = params.data?.members.find(m => m.status !== 'confirmed');

  return (
    <Dialog
      open={open}
      onOpenChange={o => {
        if (!o) cancelled.current = true;
        onOpenChange(o);
      }}
    >
      <DialogContent className='max-h-[92dvh] overflow-y-auto sm:max-w-xl'>
        <DialogHeader>
          <DialogTitle>Gợi ý phương án</DialogTitle>
          <DialogDescription className='flex items-center gap-1.5'>
            <LockIcon className='size-3.5' /> Kết quả chỉ bạn thấy cho tới khi
            bạn giữ phương án
          </DialogDescription>
        </DialogHeader>

        {suggest.isPending ? (
          <div role='status' className='space-y-4 py-6'>
            <p className='flex items-center gap-2 font-semibold'>
              <Loader2Icon className='size-4 animate-spin text-primary' />{' '}
              {STAGES[stage]}…
            </p>
            <ol className='space-y-1.5 text-sm'>
              {STAGES.map((s, i) => (
                <li
                  key={s}
                  className={
                    i <= stage
                      ? 'font-semibold text-foreground'
                      : 'text-subtle-foreground'
                  }
                >
                  {i < stage ? '✓' : i === stage ? '…' : '○'} {s}
                </li>
              ))}
            </ol>
            <p className='text-xs text-muted-foreground'>
              Lịch trình đang áp dụng không thay đổi trong lúc này.
            </p>
            <Button
              variant='outline'
              onClick={() => {
                cancelled.current = true;
                suggest.reset();
              }}
            >
              Hủy yêu cầu
            </Button>
          </div>
        ) : (
          <>
            {params.isPending ? (
              <Skeleton className='h-48' />
            ) : params.isError ? (
              <FormAlert>
                Chưa tải được tham số.{' '}
                <button
                  className='font-bold underline'
                  onClick={() => params.refetch()}
                >
                  Tải lại
                </button>
              </FormAlert>
            ) : (
              <div className='space-y-4'>
                <p className='text-sm text-muted-foreground'>
                  HarmoTrek lập phương án từ các thông tin dưới đây. Bạn chỉ
                  thấy những mục mọi người chọn chia sẻ.
                </p>
                <section>
                  <h3 className='mb-1.5 text-sm font-bold'>
                    Thành viên được tính
                  </h3>
                  <ul className='divide-y text-sm'>
                    {params.data.members.map(m => (
                      <li
                        key={m.user.id}
                        className='flex justify-between gap-3 py-1.5'
                      >
                        <span className='font-medium'>{m.user.fullName}</span>
                        <span
                          className={
                            m.status === 'confirmed'
                              ? 'font-semibold text-[#15803D]'
                              : 'text-warning-text'
                          }
                        >
                          {STATUS[m.status]}
                        </span>
                      </li>
                    ))}
                  </ul>
                  {me && (
                    <p className='mt-2 flex flex-wrap items-center gap-2 rounded-md bg-warning-tint px-3 py-2 text-sm text-warning-text'>
                      Một số khai báo chưa được xác nhận nên chưa được tính.
                      <button
                        className='font-bold underline'
                        onClick={() => {
                          onOpenChange(false);
                          onOpenDeclare();
                        }}
                      >
                        Xem lại khai báo
                      </button>
                    </p>
                  )}
                </section>
                {params.data.lines.length > 0 && (
                  <dl className='divide-y rounded-md border text-sm'>
                    {params.data.lines.map(l => (
                      <div
                        key={l.label + l.value}
                        className='grid grid-cols-[140px_1fr] gap-3 px-3 py-2'
                      >
                        <dt className='font-semibold'>{l.label}</dt>
                        <dd>{l.value}</dd>
                      </div>
                    ))}
                  </dl>
                )}
                <label className='block'>
                  <span className='mb-1.5 block text-sm font-bold'>
                    Thêm điều kiện cho lần này{' '}
                    <span className='font-normal text-muted-foreground'>
                      (không bắt buộc)
                    </span>
                  </span>
                  <Textarea
                    rows={2}
                    value={extra}
                    onChange={e => setExtra(e.target.value)}
                    placeholder='Ví dụ: chỉ đi 1 ngày, quanh Hồ Gươm'
                  />
                </label>
                <label className='flex items-start gap-2.5 text-sm'>
                  <input
                    type='checkbox'
                    checked={notify}
                    className='mt-1 size-4'
                    onChange={e => setNotify(e.target.checked)}
                  />
                  <span>
                    Báo cho nhóm khi có phương án mới{' '}
                    <span className='block text-xs text-muted-foreground'>
                      Chỉ đăng thông báo, không sao chép yêu cầu của bạn.
                    </span>
                  </span>
                </label>
              </div>
            )}
            {failure && <FormAlert>{failure}</FormAlert>}
            <DialogFooter className='items-center sm:justify-between'>
              <p className='text-xs text-muted-foreground'>
                Lịch trình đang áp dụng không thay đổi.
              </p>
              <div className='flex gap-2'>
                <Button variant='outline' onClick={() => onOpenChange(false)}>
                  Hủy
                </Button>
                <Button onClick={run} disabled={params.isPending}>
                  Gợi ý phương án
                </Button>
              </div>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}

/** UC-07-0002: keep a suggestion, optionally with a name; announces it in the conversation. */
export function KeepPlanDialog({
  tripId,
  onKept,
  onClose,
  suggestion,
}: {
  tripId: string;
  onClose: () => void;
  onKept: (id: string) => void;
  suggestion: null | PlanSuggestion;
}) {
  const keep = useKeepPlan(tripId);
  const [name, setName] = useState('');
  const [error, setError] = useState<null | string>(null);

  return (
    <Dialog
      open={!!suggestion}
      onOpenChange={o => {
        if (!o) {
          onClose();
          setName('');
          setError(null);
        }
      }}
    >
      <DialogContent className='sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>Giữ phương án</DialogTitle>
          <DialogDescription>{suggestion?.title}</DialogDescription>
        </DialogHeader>
        <label className='block'>
          <span className='mb-1.5 block text-sm font-semibold'>
            Đặt tên{' '}
            <span className='font-normal text-muted-foreground'>
              (không bắt buộc)
            </span>
          </span>
          <Input
            value={name}
            maxLength={60}
            placeholder={suggestion?.title}
            onChange={e => setName(e.target.value)}
          />
        </label>
        <p className='text-[13px] text-muted-foreground'>
          Phương án được lưu vào chuyến đi, mọi thành viên xem được và so sánh
          được. Giữ phương án chưa làm nó thành lịch trình đang áp dụng.
        </p>
        {error && <FormAlert>{error}</FormAlert>}
        <DialogFooter>
          <Button variant='outline' onClick={onClose}>
            Hủy
          </Button>
          <Button
            disabled={keep.isPending}
            onClick={() =>
              keep.mutate(
                {
                  suggestionId: suggestion!.id,
                  name: name.trim() || undefined,
                },
                {
                  onError: e => setError(ApiError.from(e).message),
                  onSuccess: () => {
                    toast.success('Đã giữ phương án và báo vào hội thoại.');
                    onKept(suggestion!.id);
                    onClose();
                    setName('');
                  },
                }
              )
            }
          >
            {keep.isPending ? 'Đang lưu…' : 'Giữ phương án'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** UC-07-0003: owner, Phó nhóm or Trưởng nhóm; a finalized plan cannot be deleted. */
export function DeletePlanDialog({
  plan,
  tripId,
  onClose,
  onDeleted,
}: {
  tripId: string;
  onClose: () => void;
  plan: null | KeptPlan;
  onDeleted?: () => void;
}) {
  const del = useDeletePlan(tripId);
  const [error, setError] = useState<null | string>(null);
  return (
    <ConfirmDialog
      destructive
      open={!!plan}
      pending={del.isPending}
      confirmLabel='Xóa phương án'
      title={`Xóa Phương án ${plan?.label}?`}
      onOpenChange={o => {
        if (!o) {
          onClose();
          setError(null);
        }
      }}
      onConfirm={() =>
        del.mutate(plan!.id, {
          onError: e => setError(ApiError.from(e).message),
          onSuccess: () => {
            toast.success('Đã xóa phương án.');
            onClose();
            onDeleted?.();
          },
        })
      }
    >
      <p>
        Phương án rời danh sách đã giữ. Các nhắc tới phương án này trong tin
        nhắn cũ sẽ hiển thị là “phương án không còn”.
      </p>
      {error && <FormAlert className='mt-3'>{error}</FormAlert>}
    </ConfirmDialog>
  );
}

/** UC-07-0006: only Trưởng nhóm; the plan is re-checked and becomes the effective itinerary. */
export function FinalizePlanDialog({
  plan,
  tripId,
  onDone,
  onClose,
}: {
  tripId: string;
  onClose: () => void;
  onDone?: () => void;
  plan: null | KeptPlan;
}) {
  const fin = useFinalizePlan(tripId);
  const [error, setError] = useState<null | string>(null);
  return (
    <ConfirmDialog
      open={!!plan}
      pending={fin.isPending}
      confirmLabel='Chốt phương án'
      title={`Chốt Phương án ${plan?.label}?`}
      onOpenChange={o => {
        if (!o) {
          onClose();
          setError(null);
        }
      }}
      onConfirm={() =>
        fin.mutate(plan!.id, {
          onError: e => setError(ApiError.from(e).message),
          onSuccess: () => {
            toast.success('Đã chốt phương án. Cả nhóm nhận được thông báo.');
            onClose();
            onDone?.();
          },
        })
      }
    >
      {plan && (
        <>
          <p>
            <strong>{plan.title}</strong>
          </p>
          <p className='tnum'>
            {plan.dayCount} ngày · {plan.stopCount} điểm · {plan.walkingKm} km
            đi bộ · ~{formatVnd(plan.costPerPerson)}/người · hợp ý{' '}
            {plan.fitScore}%
          </p>
          <p>
            Phương án được kiểm tra lại theo dữ liệu hiện tại, rồi trở thành
            lịch trình đang áp dụng. Chuyến đi chuyển sang “Chưa bắt đầu”. Các
            phương án khác vẫn được giữ.
          </p>
        </>
      )}
      {error && <FormAlert className='mt-3'>{error}</FormAlert>}
    </ConfirmDialog>
  );
}
