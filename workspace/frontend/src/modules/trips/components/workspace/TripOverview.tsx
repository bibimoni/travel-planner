'use client';

import type { Trip } from '@/modules/trips/types';
import type { PollMessage } from '@/modules/chat/types';

import Link from 'next/link';
import { CheckIcon, Loader2Icon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { formatWeekdayDate } from '@/shared/lib/format';
import { useMessages } from '@/modules/chat/services/chat.query';

type StepState = 'done' | 'todo' | 'active';

/**
 * "Tiến độ lên kế hoạch" (frame p2-00): where the trip is in the planning
 * flow, with the next action of each step.
 */
export function TripProgress({
  trip,
  keptCount,
  onDeclare,
  onSuggest,
  suggestion,
}: {
  trip: Trip;
  keptCount: number;
  onDeclare: () => void;
  onSuggest: () => void;
  /** A running or waiting AI suggestion, shown on the suggest step. */
  suggestion?: {
    busy: boolean;
    stage: string;
    attention: boolean;
    onCancel?: () => void;
  };
}) {
  const planning = trip.status === 'planning';
  const settled = !planning;
  const ended = trip.status === 'ended';
  const readOnly = trip.archived || ended;
  const myDone = trip.myDeclaration === 'confirmed';

  const steps: {
    body: string;
    title: string;
    state: StepState;
    action?: React.ReactNode;
  }[] = [
    {
      title: 'Khai báo yêu cầu',
      state: settled || myDone ? 'done' : 'active',
      action: !myDone && planning && !readOnly && (
        <Button size='sm' onClick={onDeclare}>
          Hoàn tất khai báo
        </Button>
      ),
      body: `${trip.confirmedCount}/${trip.members.length} đã xác nhận${
        myDone
          ? ''
          : trip.myDeclaration === 'draft'
            ? ' · bạn còn bản nháp'
            : ' · bạn chưa khai báo'
      }`,
    },
    {
      title: 'Gợi ý và giữ phương án',
      state: settled ? 'done' : 'active',
      body: `${keptCount} phương án đã giữ · ai cũng giữ thêm được`,
      action:
        planning && !readOnly && suggestion?.busy ? (
          <div className='space-y-2'>
            <p
              role='status'
              className='flex items-center gap-2 text-xs font-semibold text-private'
            >
              <Loader2Icon className='size-4 shrink-0 animate-spin' />
              {suggestion.stage}
            </p>
            {suggestion.onCancel && (
              <Button size='sm' variant='outline' onClick={suggestion.onCancel}>
                Hủy yêu cầu
              </Button>
            )}
          </div>
        ) : (
          planning &&
          !readOnly && (
            <Button
              size='sm'
              variant='outline'
              onClick={onSuggest}
              className='border-private/30 bg-private-tint text-private hover:bg-private-tint/70'
            >
              {suggestion?.attention
                ? 'Xem phản hồi của AI'
                : 'Gợi ý phương án'}
            </Button>
          )
        ),
    },
    {
      title: 'Chốt phương án',
      state: settled ? 'done' : 'todo',
      body: settled
        ? 'Đã chốt, lịch trình đang áp dụng'
        : 'Trưởng nhóm chốt khi cả nhóm đã khai báo',
    },
    {
      title: 'Đi và ghi chi tiêu',
      state: ended ? 'done' : settled ? 'active' : 'todo',
      body: `${
        trip.startDate ? formatWeekdayDate(trip.startDate) : 'Chưa chọn ngày'
      } · ghi khoản chi ở tab Chi tiêu`,
      action: trip.status === 'ongoing' && !trip.archived && (
        <Button asChild size='sm' variant='kinetic'>
          <Link href={ROUTES.TRIPS.LIVE(trip.id)}>Theo dõi chuyến đi</Link>
        </Button>
      ),
    },
  ];

  return (
    <section className='rounded-lg border bg-card p-4 shadow-card'>
      <div className='mb-3 flex flex-wrap items-baseline justify-between gap-2'>
        <h2 className='font-bold'>Tiến độ lên kế hoạch</h2>
        <p className='text-xs text-muted-foreground'>
          Gợi ý phương án hiện ngay tại đây, chỉ bạn thấy
        </p>
      </div>
      <div className='mb-4 h-1.5 overflow-hidden rounded-full bg-secondary'>
        <div
          className='h-full animate-grow-x rounded-full bg-[linear-gradient(90deg,#1FABEC,#0B72B9)]'
          style={{
            width: `${(steps.filter(x => x.state === 'done').length + 0.5 * steps.filter(x => x.state === 'active').length) * 25}%`,
          }}
        />
      </div>
      <ol className='grid gap-3 @xl:grid-cols-2 @4xl:grid-cols-4'>
        {steps.map((s, i) => (
          <li
            key={s.title}
            aria-current={s.state === 'active' ? 'step' : undefined}
            className={cn(
              'flex flex-col gap-2 rounded-lg border p-3',
              s.state === 'active' &&
                'border-primary bg-primary-tint-soft shadow-[0_0_0_1px_var(--primary)]',
              s.state === 'done' && 'border-[#BBF7D0] bg-[#F0FDF4]',
              s.state === 'todo' && 'border-border bg-card'
            )}
          >
            <p className='flex items-center gap-2 text-sm font-bold'>
              <span
                className={cn(
                  'grid size-5 shrink-0 place-items-center rounded-full text-[11px] font-bold',
                  s.state === 'done' && 'bg-[#16A34A] text-white',
                  s.state === 'active' &&
                    'border-2 border-primary text-primary',
                  s.state === 'todo' && 'bg-secondary text-muted-foreground'
                )}
              >
                {s.state === 'done' ? <CheckIcon className='size-3' /> : i + 1}
              </span>
              {s.title}
            </p>
            <p className='text-xs text-muted-foreground'>{s.body}</p>
            {s.action && <div className='mt-auto pt-1'>{s.action}</div>}
          </li>
        ))}
      </ol>
    </section>
  );
}

/** "Bình chọn đang mở" (frame p2-00): the latest open poll, vote in the conversation. */
export function OpenPollCard({
  tripId,
  onOpenChat,
}: {
  tripId: string;
  onOpenChat: () => void;
}) {
  const { data } = useMessages(tripId);
  const poll = data
    ?.filter((m): m is PollMessage => m.kind === 'poll' && !m.closed)
    .at(-1);
  if (!poll) return null;
  const top = Math.max(1, ...poll.options.map(o => o.votes));

  return (
    <section className='rounded-lg border bg-card p-4 shadow-card'>
      <div className='mb-2 flex items-baseline justify-between gap-2'>
        <h2 className='font-bold'>Bình chọn đang mở</h2>
        <span className='tnum text-xs text-muted-foreground'>
          {poll.votedCount}/{poll.memberCount} người đã bình chọn
        </span>
      </div>
      <p className='mb-3 font-semibold'>{poll.question}</p>
      <ul className='space-y-2.5'>
        {poll.options.map(o => (
          <li key={o.id} className='text-sm'>
            <span className='flex justify-between gap-2'>
              <span className='truncate'>{o.label}</span>
              <span className='tnum shrink-0 font-semibold'>
                {o.votes} phiếu
              </span>
            </span>
            <span className='mt-1 block h-1.5 overflow-hidden rounded-full bg-secondary'>
              <span
                className='block h-full rounded-full bg-brand'
                style={{ width: `${(o.votes / top) * 100}%` }}
              />
            </span>
          </li>
        ))}
      </ul>
      <Button variant='outline' onClick={onOpenChat} className='mt-4 w-full'>
        Bỏ phiếu trong hội thoại
      </Button>
    </section>
  );
}
