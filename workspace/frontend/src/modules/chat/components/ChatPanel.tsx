'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { TripMember } from '@/modules/trips/types';
import type {
  TextMessage,
  ChatMessage,
  ChatPlanReference,
} from '@/modules/chat/types';

import { useRef, useState, useEffect } from 'react';

import { InfoIcon } from 'lucide-react';

import { formatDayLabel } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { useMessages } from '@/modules/chat/services/chat.query';

import { Composer } from './Composer';
import { CreatePollDialog } from './CreatePollDialog';
import { keptOf, proposalOf, MessageItem, resuggestedOf } from './MessageItem';

type ChatPanelProps = {
  me: UserBrief;
  tripId: string;
  tripName: string;
  readOnly: boolean;
  members: TripMember[];
  readOnlyReason: string;
  canCloseAnyPoll: boolean;
  plans: ChatPlanReference[];
  onOpenDeclareTab: () => void;
  onOpenPlan: (planId: string) => void;
};

const dayKey = (m: ChatMessage) => m.sentAt.slice(0, 10);

type Group = {
  key: string;
  message?: ChatMessage;
  /** Consecutive system updates of one day, shown together. */
  events?: ChatMessage[];
  dayLabel: null | string;
};

/** Day separators + runs of system updates folded into one group, save those that wait for an answer. */
const groupMessages = (list: ChatMessage[]) => {
  const out: Group[] = [];
  list.forEach((m, i) => {
    const newDay = i === 0 || dayKey(list[i - 1]!) !== dayKey(m);
    const last = out.at(-1);
    const folds =
      m.kind === 'event' &&
      !proposalOf(m.text) &&
      !keptOf(m.text) &&
      !resuggestedOf(m.text);
    if (folds && !newDay && last?.events) {
      last.events.push(m);
      return;
    }
    out.push({
      key: m.id,
      dayLabel: newDay ? formatDayLabel(m.sentAt) : null,
      ...(folds ? { events: [m] } : { message: m }),
    });
  });
  return out;
};

/** The group conversation: history (UC-05-0006) and the message box (UC-05-0004). */
export function ChatPanel(props: ChatPanelProps) {
  const { me, plans, tripId, members, tripName, readOnlyReason } = props;
  const {
    data,
    isError,
    refetch,
    available,
    isPending,
    loadOlder,
    loadError,
    canLoadOlder,
    loadingOlder,
    readOnly: roomReadOnly,
  } = useMessages(tripId);
  const readOnly = props.readOnly || roomReadOnly;
  const [replyTo, setReplyTo] = useState<null | {
    id: string;
    text: string;
    authorName: string;
  }>(null);
  const [pollOpen, setPollOpen] = useState(false);
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  const end = useRef<HTMLDivElement>(null);
  const scroller = useRef<HTMLDivElement>(null);
  const stick = useRef(true);

  const count = data?.length ?? 0;
  useEffect(() => {
    if (stick.current) end.current?.scrollIntoView({ block: 'end' });
  }, [count]);

  const onScroll = () => {
    const el = scroller.current;
    if (el)
      stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 120;
  };

  const onReply = (
    m: TextMessage | Extract<ChatMessage, { kind: 'event' }>
  ) => {
    stick.current = true;
    setReplyTo({
      id: m.id,
      text: m.text.slice(0, 80),
      authorName: m.kind === 'text' ? m.author.fullName : 'HarmoTrek',
    });
  };

  const loadHistory = async () => {
    const el = scroller.current;
    if (!el || !loadOlder) return;
    const height = el.scrollHeight;
    const top = el.scrollTop;
    stick.current = false;
    await loadOlder();
    requestAnimationFrame(() => {
      el.scrollTop = top + (el.scrollHeight - height);
    });
  };

  if (!available)
    return (
      <p className='p-6 text-center text-sm text-muted-foreground'>
        Hội thoại nhóm chỉ khả dụng cho các chuyến đi bạn tạo trên HarmoTrek.
      </p>
    );

  return (
    <div className='flex h-full min-h-0 flex-col'>
      <div
        ref={scroller}
        onScroll={onScroll}
        className='min-h-0 flex-1 space-y-4 overflow-y-auto bg-[#EEF2F7] px-4 py-4'
      >
        {canLoadOlder && (
          <div className='text-center'>
            <Button
              size='sm'
              variant='outline'
              onClick={loadHistory}
              disabled={loadingOlder}
            >
              {loadingOlder ? 'Đang tải…' : 'Xem tin nhắn cũ hơn'}
            </Button>
            {loadError && (
              <p role='alert' className='mt-1 text-xs text-destructive-text'>
                {loadError}
              </p>
            )}
          </div>
        )}
        {isPending ? (
          <div className='space-y-4'>
            {[0, 1, 2].map(i => (
              <Skeleton key={i} className='h-16 w-3/4' />
            ))}
          </div>
        ) : isError ? (
          // Never show old data as if it were current (UC-05-0006 exception).
          <div className='py-10 text-center text-sm'>
            <p className='mb-2 font-semibold'>Chưa tải được hội thoại.</p>
            <Button size='sm' variant='outline' onClick={() => refetch()}>
              Tải lại
            </Button>
          </div>
        ) : (
          groupMessages(data ?? []).map(g => (
            <div key={g.key}>
              {g.dayLabel && (
                <p className='mb-3 flex justify-center'>
                  <span className='rounded-full bg-card/80 px-3 py-0.5 text-[11px] font-semibold text-muted-foreground shadow-[0_0_0_1px_var(--border)]'>
                    {g.dayLabel}
                  </span>
                </p>
              )}
              {g.events && g.events.length >= 3 && !expanded.has(g.key) ? (
                <div className='flex justify-center'>
                  <button
                    type='button'
                    onClick={() => setExpanded(s => new Set(s).add(g.key))}
                    className='inline-flex items-center gap-2 rounded-2xl border border-border/70 bg-card/80 px-3 py-1.5 text-xs text-muted-foreground hover:text-foreground'
                  >
                    <InfoIcon className='size-3.5 text-primary' />
                    {g.events.length} cập nhật từ hệ thống ·{' '}
                    <span className='font-semibold text-primary'>Xem</span>
                  </button>
                </div>
              ) : (
                <div className={g.events ? 'space-y-1.5' : undefined}>
                  {(g.events ?? [g.message!]).map(m => (
                    <MessageItem
                      me={me}
                      key={m.id}
                      message={m}
                      tripId={tripId}
                      onReply={onReply}
                      readOnly={readOnly}
                      onOpenPlan={props.onOpenPlan}
                      canCloseAnyPoll={props.canCloseAnyPoll}
                      onOpenDeclareTab={props.onOpenDeclareTab}
                    />
                  ))}
                </div>
              )}
            </div>
          ))
        )}
        <div ref={end} />
      </div>
      {!isPending && !isError && (
        <Composer
          plans={plans}
          tripId={tripId}
          members={members}
          replyTo={replyTo}
          readOnly={readOnly}
          onOpenPoll={() => setPollOpen(true)}
          onCancelReply={() => setReplyTo(null)}
          readOnlyReason={readOnlyReason || 'Hội thoại chỉ để xem lại.'}
        />
      )}
      <CreatePollDialog
        open={pollOpen}
        tripId={tripId}
        tripName={tripName}
        onOpenChange={setPollOpen}
      />
    </div>
  );
}
