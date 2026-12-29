'use client';

import type { Adjustment } from '@/modules/tracking/types';

import { useState } from 'react';

import { toast } from 'sonner';
import { LockIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatTime } from '@/shared/lib/format';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import {
  usePostAdjustment,
  useApplyAdjustment,
} from '@/modules/tracking/services/tracking.query';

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
const MARK = { add: '+', move: '→', remove: '−', warning: '!', replace: '⇄' };

/** One adjustment proposal; Trưởng nhóm can apply a pending one (UC-08-0004). */
export function AdjustmentCard({
  adj,
  isMine,
  tripId,
  isLeader,
  onSendNew,
  highlighted,
}: {
  tripId: string;
  isMine: boolean;
  adj: Adjustment;
  isLeader: boolean;
  highlighted?: boolean;
  onSendNew: () => void;
}) {
  const apply = useApplyAdjustment(tripId);
  const postAgain = usePostAdjustment(tripId);
  const [confirm, setConfirm] = useState(false);
  const [error, setError] = useState<null | {
    message: string;
    expired: boolean;
  }>(null);

  const changes = (
    <ul className='space-y-1 text-sm' aria-label='Khác biệt với lịch hiện hành'>
      {adj.changes.map(c => (
        <li key={c.text} className='flex gap-2'>
          <span aria-hidden className='w-4 text-center font-bold text-primary'>
            {MARK[c.kind]}
          </span>
          {c.text}
        </li>
      ))}
    </ul>
  );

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
      {changes}
      {adj.note && (
        <p className='text-xs text-private'>
          <LockIcon aria-hidden className='mr-1 inline size-3' />
          Ghi chú riêng: {adj.note}
        </p>
      )}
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
      {adj.status === 'expired' && (
        <p className='text-xs text-muted-foreground'>
          Lịch trình đã đổi hoặc chuyến đi đã kết thúc sau khi gửi, nên đề xuất
          này không áp dụng được nữa.
        </p>
      )}
      {isMine && adj.status === 'pending' && adj.posted === false && (
        <div className='flex flex-wrap items-center gap-2 text-xs text-warning-text'>
          Hội thoại chưa nhận được đề xuất này.
          <Button
            size='xs'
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
                expired: /^ADJUSTMENT_(EXPIRED|INVALID)$/.test(err.code ?? ''),
              });
              setConfirm(false);
            },
          })
        }
      >
        <p>
          {REASON[adj.reason]} · {adj.scope}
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
