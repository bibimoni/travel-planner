'use client';

import type { PollMessage } from '@/modules/chat/types';

import { useState } from 'react';

import { PlusIcon, LockIcon, BarChart3Icon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatTime } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import {
  useVote,
  useClosePoll,
  useAddPollOption,
} from '@/modules/chat/services/chat.query';

type PollCardProps = {
  myId: string;
  tripId: string;
  poll: PollMessage;
  readOnly: boolean;
  /** Trưởng nhóm / Phó nhóm can close any poll (UC-05-0013). */
  canCloseAny: boolean;
};

/** Poll in the conversation: vote (UC-05-0012), add an option, close (UC-05-0013). */
export function PollCard({
  poll,
  myId,
  tripId,
  readOnly,
  canCloseAny,
}: PollCardProps) {
  const vote = useVote(tripId);
  const close = useClosePoll(tripId);
  const addOption = useAddPollOption(tripId);
  const [adding, setAdding] = useState(false);
  const [label, setLabel] = useState('');
  const [error, setError] = useState<null | string>(null);
  const [confirmClose, setConfirmClose] = useState(false);

  const open = !poll.closed && !readOnly;
  const canClose = open && (poll.author.id === myId || canCloseAny);
  const mine = poll.options.filter(o => o.votedByMe).map(o => o.id);

  const pick = (optionId: string) => {
    // Single answer replaces the previous pick; multiple answers toggles.
    const next = poll.multiple
      ? mine.includes(optionId)
        ? mine.filter(i => i !== optionId)
        : [...mine, optionId]
      : mine.includes(optionId)
        ? []
        : [optionId];
    vote.mutate({ optionIds: next, pollId: poll.pollId });
  };

  const submitOption = () =>
    addOption.mutate(
      { label, pollId: poll.pollId },
      {
        onError: e => setError(ApiError.from(e).message),
        onSuccess: () => {
          setLabel('');
          setAdding(false);
          setError(null);
        },
      }
    );

  return (
    <div className='rounded-lg border bg-card p-4 shadow-card'>
      <p className='mb-2 flex items-center gap-2 text-xs text-muted-foreground'>
        <BarChart3Icon className='size-3.5' /> Bình chọn ·{' '}
        <UserAvatar size='xs' user={poll.author} />
        {poll.author.fullName} · {poll.votedCount}/{poll.memberCount} người đã
        bình chọn
        {poll.closed && (
          <span className='ml-auto rounded-full bg-secondary px-2 py-0.5 font-bold'>
            Đã đóng
          </span>
        )}
      </p>
      <p className='mb-3 font-bold'>{poll.question}</p>

      <ul className='space-y-2'>
        {poll.options.map(o => {
          const pct = poll.votedCount
            ? Math.round((o.votes / poll.votedCount) * 100)
            : 0;
          return (
            <li key={o.id}>
              <button
                type='button'
                aria-pressed={o.votedByMe}
                onClick={() => pick(o.id)}
                disabled={!open || vote.isPending}
                className={cn(
                  'relative flex w-full items-center gap-3 overflow-hidden rounded-md border px-3 py-2 text-left text-sm transition-colors',
                  o.votedByMe ? 'border-primary' : 'border-input',
                  open && 'hover:border-primary'
                )}
              >
                <span
                  aria-hidden
                  style={{ width: `${pct}%` }}
                  className={cn(
                    'absolute inset-y-0 left-0 transition-[width] duration-500',
                    o.votedByMe ? 'bg-primary-tint' : 'bg-secondary'
                  )}
                />
                <span className='relative flex-1'>
                  {o.label}
                  {o.addedBy && (
                    <span className='ml-1.5 text-xs text-subtle-foreground'>
                      thêm bởi {o.addedBy}
                    </span>
                  )}
                </span>
                <span className='tnum relative font-bold'>{pct}%</span>
              </button>
            </li>
          );
        })}
      </ul>

      {open && (
        <div className='mt-3'>
          {adding ? (
            <div>
              <div className='flex gap-2'>
                <input
                  autoFocus
                  value={label}
                  maxLength={80}
                  aria-label='Lựa chọn mới'
                  placeholder='Lựa chọn mới'
                  onChange={e => setLabel(e.target.value)}
                  onKeyDown={e =>
                    e.key === 'Enter' && label.trim() && submitOption()
                  }
                  className='h-9 flex-1 rounded-md border border-input bg-card px-3 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
                />
                <Button
                  size='sm'
                  onClick={submitOption}
                  disabled={!label.trim() || addOption.isPending}
                >
                  Thêm
                </Button>
                <Button
                  size='sm'
                  variant='ghost'
                  onClick={() => {
                    setAdding(false);
                    setError(null);
                  }}
                >
                  Hủy
                </Button>
              </div>
              {error && (
                <p role='alert' className='mt-1 text-xs text-destructive-text'>
                  {error}
                </p>
              )}
            </div>
          ) : (
            <div className='flex items-center gap-3'>
              <button
                onClick={() => setAdding(true)}
                className='flex items-center gap-1 text-sm font-bold text-primary hover:underline'
              >
                <PlusIcon className='size-4' /> Thêm lựa chọn
              </button>
              {canClose && (
                <Button
                  size='xs'
                  variant='outline'
                  className='ml-auto'
                  onClick={() => setConfirmClose(true)}
                >
                  Đóng bình chọn
                </Button>
              )}
            </div>
          )}
        </div>
      )}
      <p className='mt-3 flex items-center gap-1.5 text-xs text-muted-foreground'>
        <LockIcon className='size-3' /> Kết quả để tham khảo, Trưởng nhóm sẽ
        quyết định.
        {poll.closesAt && !poll.closed && (
          <span className='ml-auto'>
            Tự đóng lúc {formatTime(poll.closesAt)}
          </span>
        )}
      </p>

      <ConfirmDialog
        open={confirmClose}
        title='Đóng bình chọn?'
        pending={close.isPending}
        confirmLabel='Đóng bình chọn'
        onOpenChange={setConfirmClose}
        onConfirm={() =>
          close.mutate(poll.pollId, { onSettled: () => setConfirmClose(false) })
        }
      >
        <p>
          Sau khi đóng, không ai bỏ phiếu thêm được và kết quả được đăng cho cả
          nhóm. Đóng bình chọn không chốt hay đổi phương án lịch trình.
        </p>
      </ConfirmDialog>
    </div>
  );
}
