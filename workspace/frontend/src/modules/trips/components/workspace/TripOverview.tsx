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
import { suggestBlocker } from '@/modules/trips/components/tripStatus';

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
  suggesting,
}: {
  trip: Trip;
  keptCount: number;
  /** The solver is working on a suggestion. */
  suggesting?: boolean;
  onDeclare: () => void;
  onSuggest: () => void;
}) {
  const planning = trip.status === 'planning';
  // Gin can end a chuyến đi that never had a phương án chốt.
  const settled = !planning && trip.scheduleId !== null;
  const ended = trip.status === 'ended';
  const readOnly = trip.archived || ended;
  const blocker = suggestBlocker(trip);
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
          {!trip.startDate && trip.myRole !== 'member'
            ? 'Đặt ngày & khai báo'
            : 'Hoàn tất khai báo'}
        </Button>
      ),
      body:
        !trip.startDate && planning && !readOnly && !myDone
          ? trip.myRole !== 'member'
            ? 'Chưa chọn ngày đi · đặt ngày trước khi khai báo'
            : 'Chưa chọn ngày đi · chờ trưởng nhóm đặt ngày'
          : `${trip.confirmedCount}/${trip.members.length} đã xác nhận${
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
      body:
        planning && !readOnly && blocker
          ? blocker
          : `${keptCount} phương án đã giữ`,
      action:
        planning && !readOnly && suggesting ? (
          <p
            role='status'
            className='flex items-center gap-2 text-xs font-semibold text-private'
          >
            <Loader2Icon className='size-4 shrink-0 animate-spin' />
            Đang xếp lịch…
          </p>
        ) : (
          planning &&
          !readOnly && (
            <Button
              size='sm'
              variant='outline'
              onClick={onSuggest}
              disabled={!!blocker}
              className='border-private/30 bg-private-tint text-private hover:bg-private-tint/70'
            >
              Gợi ý phương án
            </Button>
          )
        ),
    },
    {
      title: 'Chốt phương án',
      state: settled ? 'done' : 'todo',
      body: settled
        ? 'Đã chốt, lịch trình đang có hiệu lực'
        : ended
          ? 'Chuyến đi kết thúc khi chưa chốt phương án'
          : 'Chưa chốt phương án',
    },
    {
      title: 'Đi và ghi chi tiêu',
      state: ended ? 'done' : settled ? 'active' : 'todo',
      body: trip.startDate
        ? formatWeekdayDate(trip.startDate)
        : 'Chưa chọn ngày',
      action: trip.status === 'ongoing' && !trip.archived && (
        <Button asChild size='sm' variant='kinetic'>
          <Link href={ROUTES.TRIPS.LIVE(trip.id)}>Theo dõi chuyến đi</Link>
        </Button>
      ),
    },
  ];

  const doneCount = steps.filter(x => x.state === 'done').length;
  const activeCount = steps.filter(x => x.state === 'active').length;
  const progressPct = (doneCount + 0.5 * activeCount) * 25;

  return (
    <section
      aria-label='Tiến độ lên kế hoạch'
      className='overflow-hidden rounded-xl border bg-card shadow-card'
    >
      <div className='flex flex-wrap items-center justify-between gap-3 border-b bg-secondary/40 px-4 py-2.5'>
        <div className='flex items-center gap-2.5'>
          <h2 className='text-sm font-bold text-foreground'>
            Tiến độ lên kế hoạch
          </h2>
          <span className='tnum rounded-full bg-background px-2 py-0.5 text-xs font-semibold text-muted-foreground ring-1 ring-border'>
            {doneCount}/{steps.length} bước
          </span>
        </div>
        <div className='h-1.5 w-32 overflow-hidden rounded-full bg-secondary sm:w-44'>
          <div
            style={{ width: `${progressPct}%` }}
            className='h-full rounded-full bg-[linear-gradient(90deg,#1FABEC,#0B72B9)] transition-[width] duration-200'
          />
        </div>
      </div>

      <ol className='grid divide-y @xl:grid-cols-2 @xl:divide-y-0 @4xl:grid-cols-4 @4xl:divide-x'>
        {steps.map((s, i) => (
          <li
            key={s.title}
            aria-current={s.state === 'active' ? 'step' : undefined}
            className={cn(
              'flex flex-col gap-1.5 px-4 py-3 transition-colors',
              s.state === 'active' && 'bg-primary-tint-soft/70',
              s.state === 'done' && 'bg-[#F0FDF4]/60',
              s.state === 'todo' && 'bg-card'
            )}
          >
            <div className='flex items-center gap-2'>
              <span
                className={cn(
                  'grid size-5 shrink-0 place-items-center rounded-full text-[11px] font-bold',
                  s.state === 'done' && 'bg-[#16A34A] text-white',
                  s.state === 'active' && 'bg-primary text-primary-foreground',
                  s.state === 'todo' && 'bg-secondary text-muted-foreground'
                )}
              >
                {s.state === 'done' ? <CheckIcon className='size-3' /> : i + 1}
              </span>
              <p
                className={cn(
                  'text-sm leading-snug font-semibold',
                  s.state === 'todo'
                    ? 'text-muted-foreground'
                    : 'text-foreground'
                )}
              >
                {s.title}
              </p>
            </div>
            <p className='pl-7 text-xs leading-relaxed text-muted-foreground'>
              {s.body}
            </p>
            {s.action && <div className='mt-auto pt-1.5 pl-7'>{s.action}</div>}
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
