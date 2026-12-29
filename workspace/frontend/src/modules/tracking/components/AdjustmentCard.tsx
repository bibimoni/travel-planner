'use client';

import type { ItineraryStop } from '@/modules/plans/types';
import type { Adjustment } from '@/modules/tracking/types';

import { useState } from 'react';

import { toast } from 'sonner';
import { LockIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatRelative } from '@/shared/lib/format';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { diffStops, proposalTitle } from '@/modules/tracking/stopDiff';
import {
  usePostAdjustment,
  useApplyAdjustment,
} from '@/modules/tracking/services/tracking.query';

import { ChangeList } from './ChangeList';

const STATUS = {
  applied: (
    <Badge size='sm' variant='success'>
      Đã áp dụng
    </Badge>
  ),
  pending: (
    <Badge size='sm' variant='warning'>
      Chờ áp dụng
    </Badge>
  ),
  expired: (
    <Badge size='sm' variant='secondary'>
      Hết hiệu lực
    </Badge>
  ),
};

/** One adjustment proposal; Trưởng nhóm can apply a pending one (UC-08-0004). */
export function AdjustmentCard({
  adj,
  isMine,
  tripId,
  current,
  isLeader,
  onSendNew,
  highlighted,
}: {
  tripId: string;
  isMine: boolean;
  adj: Adjustment;
  isLeader: boolean;
  highlighted?: boolean;
  /** Absent once the trip takes no more proposals. */
  onSendNew?: () => void;
  /** That day in the lịch trình in force, to compare a pending proposal with. */
  current?: ItineraryStop[];
}) {
  const apply = useApplyAdjustment(tripId);
  const postAgain = usePostAdjustment(tripId);
  const [confirm, setConfirm] = useState(false);
  const [error, setError] = useState<null | {
    message: string;
    expired: boolean;
  }>(null);

  const [later, setLater] = useState(false);

  const pending = adj.status === 'pending';
  // Once settled, the lịch trình in force is no longer what it was compared with.
  const diff = pending && current ? diffStops(current, adj.stops) : undefined;
  const title = proposalTitle(adj.reason, diff);
  const changes = <ChangeList diff={diff} changes={adj.changes} />;

  return (
    <article
      id={`adj-${adj.id}`}
      className={cn(
        'scroll-mt-4 space-y-3 rounded-lg border bg-card p-4',
        pending && 'border-2 border-warning shadow-card',
        highlighted && 'ring-2 ring-brand ring-offset-2'
      )}
    >
      <header className='space-y-1'>
        <div className='flex items-start justify-between gap-3'>
          <h4
            className={cn(
              'leading-snug font-bold text-balance',
              pending ? 'text-base' : 'text-sm'
            )}
          >
            {title}
          </h4>
          {STATUS[adj.status]}
        </div>
        <p className='text-sm text-muted-foreground'>
          <span>Đề xuất của {adj.author.fullName}</span> ·{' '}
          {formatRelative(adj.createdAt)}
        </p>
        <p className='text-sm text-muted-foreground'>
          {pending ? 'Ảnh hưởng ' : ''}
          {adj.scope}
        </p>
      </header>
      {!later && changes}
      {!later && adj.note && (
        <p className='rounded-md bg-private-tint px-3 py-2 text-sm text-private'>
          <LockIcon aria-hidden className='mr-1.5 inline size-3.5' />
          Ghi chú riêng: {adj.note}
        </p>
      )}
      {adj.status === 'applied' && adj.appliedBy && (
        <p className='text-sm text-muted-foreground'>
          {adj.appliedBy.fullName} áp dụng{' '}
          {formatRelative(adj.appliedAt!).toLowerCase()}
        </p>
      )}
      {pending &&
        (!isLeader ? (
          <p className='text-sm text-muted-foreground'>
            Đang chờ Trưởng nhóm áp dụng. Lịch trình chưa thay đổi.
          </p>
        ) : later ? (
          <Button
            size='lg'
            variant='outline'
            className='w-full'
            onClick={() => setLater(false)}
          >
            Xem lại đề xuất
          </Button>
        ) : (
          <div className='grid grid-cols-2 gap-2'>
            <Button size='lg' onClick={() => setConfirm(true)}>
              Áp dụng
            </Button>
            <Button size='lg' variant='outline' onClick={() => setLater(true)}>
              Để sau
            </Button>
          </div>
        ))}
      {adj.status === 'expired' && (
        <div className='text-sm text-muted-foreground'>
          <p>
            Lịch trình đã đổi hoặc chuyến đi đã kết thúc sau khi gửi, nên đề
            xuất này không áp dụng được nữa.
          </p>
          {onSendNew && (isLeader || isMine) && !error && (
            <Button
              size='lg'
              variant='link'
              onClick={onSendNew}
              className='-mb-3 h-11'
            >
              Gửi đề xuất mới
            </Button>
          )}
        </div>
      )}
      {isMine && pending && adj.posted === false && (
        <div className='flex flex-wrap items-center justify-between gap-2 rounded-md bg-warning-tint px-3 py-2 text-sm text-warning-text'>
          Hội thoại chưa nhận được đề xuất này.
          <Button
            size='lg'
            variant='outline'
            disabled={postAgain.isPending}
            onClick={() => {
              setError(null);
              postAgain.mutate(adj.id, {
                onSuccess: () => toast.success('Đã đăng vào hội thoại.'),
                onError: e =>
                  setError({
                    expired: false,
                    message: ApiError.from(e).message,
                  }),
              });
            }}
          >
            {postAgain.isPending ? 'Đang đăng…' : 'Đăng lại'}
          </Button>
        </div>
      )}
      {error && (
        <FormAlert>
          {error.message}{' '}
          {error.expired && onSendNew && (
            <button
              onClick={onSendNew}
              className='min-h-11 font-bold underline'
            >
              Gửi đề xuất mới
            </button>
          )}
        </FormAlert>
      )}
      <ConfirmDialog
        open={confirm}
        confirmLabel='Áp dụng'
        pending={apply.isPending}
        onOpenChange={setConfirm}
        title='Áp dụng đề xuất này?'
        onConfirm={() =>
          apply.mutate(adj.id, {
            onSuccess: () => {
              toast.success('Đã áp dụng. Cả nhóm thấy lịch mới.');
              setConfirm(false);
            },
            onError: e => {
              const err = ApiError.from(e);
              setError({
                message: err.message,
                expired: /^ADJUSTMENT_(EXPIRED|INVALID)$/.test(err.code ?? ''),
              });
              setConfirm(false);
            },
          })
        }
      >
        <p>
          <strong className='text-foreground'>{title}</strong>
          <br />
          {adj.scope}
        </p>
        {changes}
        <p>
          Lịch trình đang có hiệu lực đổi theo đề xuất này. Các đề xuất khác
          đang chờ sẽ hết hiệu lực.
        </p>
      </ConfirmDialog>
    </article>
  );
}
