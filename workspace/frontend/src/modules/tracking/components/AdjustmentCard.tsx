'use client';

import type { Adjustment } from '@/modules/tracking/types';

import { useState } from 'react';

import { toast } from 'sonner';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatTime } from '@/shared/lib/format';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { useApplyAdjustment } from '@/modules/tracking/services/tracking.query';

const REASON = {
  weather: 'Trời mưa',
  other: 'Lý do khác',
  tired: 'Mệt, muốn nghỉ',
  late: 'Cả nhóm đang trễ',
  closed: 'Địa điểm đóng cửa',
};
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
const MARK = { add: '+', move: '→', remove: '−', replace: '⇄' };

/** One adjustment proposal; Trưởng nhóm can apply a pending one (UC-08-0004). */
export function AdjustmentCard({
  adj,
  tripId,
  isLeader,
  onSendNew,
  highlighted,
}: {
  tripId: string;
  adj: Adjustment;
  isLeader: boolean;
  highlighted?: boolean;
  onSendNew: () => void;
}) {
  const apply = useApplyAdjustment(tripId);
  const [confirm, setConfirm] = useState(false);
  const [error, setError] = useState<null | {
    message: string;
    expired: boolean;
  }>(null);

  return (
    <article
      id={`adj-${adj.id}`}
      className={cn(
        'space-y-2 rounded-lg bg-card p-3 shadow-card',
        highlighted && 'ring-2 ring-brand'
      )}
    >
      <header className='flex items-start justify-between gap-2'>
        <div>
          <p className='text-sm font-bold'>Đề xuất của {adj.author.fullName}</p>
          <p className='text-xs text-muted-foreground'>
            {REASON[adj.reason]} · {formatTime(adj.createdAt)} · {adj.scope}
          </p>
        </div>
        {STATUS[adj.status]}
      </header>
      <ul
        className='space-y-1 text-sm'
        aria-label='Khác biệt với lịch hiện hành'
      >
        {adj.changes.map(c => (
          <li key={c.text} className='flex gap-2'>
            <span
              aria-hidden
              className='w-4 text-center font-bold text-primary'
            >
              {MARK[c.kind]}
            </span>
            {c.text}
          </li>
        ))}
      </ul>
      {adj.status === 'applied' && adj.appliedBy && (
        <p className='text-xs text-muted-foreground'>
          {adj.appliedBy.fullName} đã áp dụng lúc {formatTime(adj.appliedAt!)}
        </p>
      )}
      {adj.status === 'pending' &&
        (isLeader ? (
          <Button size='sm' variant='kinetic' onClick={() => setConfirm(true)}>
            Áp dụng
          </Button>
        ) : (
          <p className='text-xs text-muted-foreground'>
            Đang chờ Trưởng nhóm áp dụng. Lịch trình chưa thay đổi.
          </p>
        ))}
      {error && (
        <FormAlert>
          {error.message}{' '}
          {error.expired && (
            <button onClick={onSendNew} className='font-bold underline'>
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
                expired: err.code === 'ADJUSTMENT_EXPIRED',
              });
              setConfirm(false);
            },
          })
        }
      >
        <p>
          Phần chặng còn lại ({adj.scope.toLowerCase()}) được thay bằng phương
          án điều chỉnh. Các đề xuất khác đang chờ sẽ hết hiệu lực.
        </p>
      </ConfirmDialog>
    </article>
  );
}
