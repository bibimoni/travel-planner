'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { Declaration } from '@/modules/declarations/types';
import type { ChatMessage, TextMessage } from '@/modules/chat/types';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import {
  FlagIcon,
  InfoIcon,
  LockIcon,
  RouteIcon,
  UsersIcon,
  ReplyIcon,
  Trash2Icon,
  SparklesIcon,
  PaperclipIcon,
  CircleCheckIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { RichText } from '@/shared/components/RichText';
import { downloadMatrixAttachment } from '@/shared/lib/matrix';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { useDeleteMessage } from '@/modules/chat/services/chat.query';
import { nameColor, UserAvatar } from '@/shared/components/UserAvatar';
import { formatVnd, formatTime, formatBytes } from '@/shared/lib/format';
import { DeclarationReview } from '@/modules/declarations/components/DeclarationReview';
import { AssistantMarkdown } from '@/modules/assistant-mock/components/AssistantMarkdown';
import { useConfirmDeclaration } from '@/modules/declarations/services/declarations.query';
import { useAssistantKeptPlans } from '@/modules/assistant-mock/components/AssistantPlanResults';

import { PollCard } from './PollCard';
import { KeptPlanCard } from './KeptPlanCard';

type MessageItemProps = {
  me: UserBrief;
  tripId: string;
  readOnly: boolean;
  message: ChatMessage;
  canCloseAnyPoll: boolean;
  onOpenDeclareTab: () => void;
  onOpenPlan: (planId: string) => void;
  onReply: (m: TextMessage | Extract<ChatMessage, { kind: 'event' }>) => void;
};

/** Set by Gin on the assistant's public answers; only the server can post notices. */
const AI_PREFIX = 'HarmoTrek AI: ';

/** A kept-plan notice of the server: who kept it, its name and its id (UC-07-0002). */
export const keptOf = (text: string) =>
  /^([\s\S]+?) đã lưu phương án “([\s\S]+)”\. Xem phương án tại \S*\/plans\/([\w-]+)$/.exec(
    text
  );

/** The server ends a proposal's notice with where to read and apply it. */
export const proposalOf = (text: string) =>
  /^([\s\S]+) Trưởng nhóm xem và áp dụng tại \S*\/live\?adjustment=([\w-]+)$/.exec(
    text
  );

/** The server says it suggested again after the nhóm changed (UC-07-0001 1.2). */
export const resuggestedOf = (text: string) =>
  /^([\s\S]+) Xem ở tab Lịch trình: \S*\/trips\/[\w-]+\/itinerary$/.exec(text);

/** Icon for a system update, from what it is about. */
function EventIcon({ text }: { text: string }) {
  const className = 'mt-px size-3.5 shrink-0 text-primary';
  if (/chốt|áp dụng/i.test(text))
    return <CircleCheckIcon className={className} />;
  if (/tham gia|mời|rời|loại/i.test(text))
    return <UsersIcon className={className} />;
  if (/kết thúc|lưu trữ/i.test(text)) return <FlagIcon className={className} />;
  if (/phương án|đề xuất/i.test(text))
    return <RouteIcon className={className} />;
  return <InfoIcon className={className} />;
}

/** One entry of the conversation, by kind (UC-05-0006). */
export function MessageItem(props: MessageItemProps) {
  const { message: m } = props;
  switch (m.kind) {
    case 'text':
      return <TextBubble {...props} message={m} />;
    case 'event':
      if (m.text.startsWith(AI_PREFIX))
        return (
          <div className='max-w-xl space-y-1'>
            <p className='flex items-center gap-1.5 text-xs font-semibold text-primary'>
              <span className='grid size-6 place-items-center rounded-full bg-primary/10'>
                <SparklesIcon aria-hidden className='size-3.5' />
              </span>
              HarmoTrek AI
            </p>
            <div className='rounded-xl border bg-card px-3 py-2 text-sm'>
              <AssistantMarkdown text={m.text.slice(AI_PREFIX.length)} />
            </div>
          </div>
        );
      {
        const proposal = proposalOf(m.text);
        const kept = keptOf(m.text);
        const resuggested = resuggestedOf(m.text);
        const line = (
          <div className='group/msg flex items-center justify-center gap-1.5'>
            <p className='inline-flex max-w-[92%] items-start gap-2 rounded-2xl border border-border/70 bg-card/80 px-3 py-1.5 text-left text-xs text-muted-foreground'>
              <EventIcon text={m.text} />
              <span>
                {proposal ? (
                  <>
                    {proposal[1]}{' '}
                    <Link
                      className='font-bold text-primary hover:underline'
                      href={ROUTES.TRIPS.LIVE(props.tripId, proposal[2])}
                    >
                      Mở đề xuất
                    </Link>
                  </>
                ) : resuggested ? (
                  <>
                    {resuggested[1]}{' '}
                    <Link
                      className='font-bold text-primary hover:underline'
                      href={ROUTES.TRIPS.TAB(props.tripId, 'itinerary')}
                    >
                      Mở lịch trình
                    </Link>
                  </>
                ) : kept ? (
                  `${kept[1]} đã lưu phương án “${kept[2]}”.`
                ) : (
                  m.text
                )}
              </span>
            </p>
            {!props.readOnly && (
              <button
                onClick={() => props.onReply(m)}
                aria-label='Trả lời tin nhắn hệ thống'
                className='text-muted-foreground opacity-0 transition-opacity group-hover/msg:opacity-100 focus-visible:opacity-100'
              >
                <ReplyIcon className='size-3.5' />
              </button>
            )}
          </div>
        );
        return kept ? (
          <KeptPlanCard
            fallback={line}
            planId={kept[3]!}
            tripId={props.tripId}
          />
        ) : (
          line
        );
      }
    case 'poll':
      return (
        <div className='max-w-xl'>
          <PollCard
            poll={m}
            myId={props.me.id}
            tripId={props.tripId}
            readOnly={props.readOnly}
            canCloseAny={props.canCloseAnyPoll}
          />
        </div>
      );
    case 'adjustment': {
      const STATUS = {
        applied: 'Đã áp dụng',
        expired: 'Hết hiệu lực',
        pending: 'Chờ Trưởng nhóm áp dụng',
      };
      return (
        <div className='max-w-xl space-y-1.5'>
          <p className='text-xs text-muted-foreground'>
            Hệ thống ·{' '}
            <strong className='text-foreground'>@{m.author.fullName}</strong>{' '}
            gửi đề xuất điều chỉnh
          </p>
          <div className='rounded-lg border border-l-4 border-l-warning bg-card p-3 shadow-card'>
            <p className='text-sm font-bold'>{m.adjustment.scope}</p>
            <ul className='mt-1 list-inside list-disc text-sm'>
              {m.adjustment.changes.map(c => (
                <li key={c.text}>{c.text}</li>
              ))}
            </ul>
            <div className='mt-2 flex items-center gap-3'>
              <Button asChild size='xs' variant='outline'>
                <Link href={ROUTES.TRIPS.LIVE(props.tripId, m.adjustment.id)}>
                  Mở đề xuất
                </Link>
              </Button>
              <span
                className={cn(
                  'text-xs font-semibold',
                  m.adjustment.status === 'pending'
                    ? 'text-warning-text'
                    : 'text-muted-foreground'
                )}
              >
                {STATUS[m.adjustment.status]}
              </span>
            </div>
          </div>
        </div>
      );
    }
    case 'plan_kept':
      return (
        <div className='max-w-xl space-y-1.5'>
          <p className='text-xs text-muted-foreground'>
            Hệ thống · Một phương án từ{' '}
            <strong className='text-foreground'>@{m.author.fullName}</strong> đã
            được lưu
          </p>
          <div className='flex items-center gap-3 rounded-lg border border-l-4 border-l-primary bg-card p-3 shadow-card'>
            <div className='min-w-0 flex-1'>
              <p className='font-bold'>
                Phương án {m.plan.label} · {m.plan.title}
              </p>
              <p className='tnum text-xs text-muted-foreground'>
                {m.plan.dayCount} ngày · {m.plan.stopCount} điểm ·{' '}
                {m.plan.walkingKm} km đi bộ · ~{formatVnd(m.plan.costPerPerson)}
                /người
              </p>
              {m.plan.deleted ? (
                <p className='mt-2 text-xs font-semibold text-muted-foreground'>
                  Phương án không còn
                </p>
              ) : (
                <Button
                  size='xs'
                  className='mt-2'
                  variant='outline'
                  onClick={() => props.onOpenPlan(m.plan.id)}
                >
                  Xem chi tiết
                </Button>
              )}
            </div>
            <div className='text-right'>
              <p className='tnum text-xl font-bold text-primary'>
                {m.plan.fitScore}%
              </p>
              <p className='text-[11px] text-muted-foreground'>Hợp ý nhóm</p>
            </div>
          </div>
        </div>
      );
    case 'private_request':
      return <PrivateRequest {...props} message={m} />;
    case 'private_suggestion':
      return (
        <div className='ml-auto max-w-xl rounded-lg border border-dashed border-private/40 bg-private-tint p-3 text-sm'>
          <p className='mb-1 flex items-center gap-1.5 text-[11px] font-bold text-private'>
            <SparklesIcon className='size-3.5' /> Gợi ý từ HarmoTrek · Chỉ mình
            bạn thấy
          </p>
          <p>{m.text}</p>
          {m.note && (
            <p className='mt-1 text-xs font-semibold text-private'>{m.note}</p>
          )}
        </div>
      );
  }
}

function TextBubble({
  me,
  tripId,
  onReply,
  readOnly,
  message: m,
}: MessageItemProps & { message: TextMessage }) {
  const own = m.author.id === me.id;
  const del = useDeleteMessage(tripId);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const kept = useAssistantKeptPlans(tripId, isGinTripId(tripId)).data;
  const gonePlan = kept && ((id: string) => !kept.some(p => p.id === id));

  return (
    <div className={cn('group/msg flex gap-2.5', own && 'flex-row-reverse')}>
      <UserAvatar size='md' user={m.author} className='mt-5' />
      <div
        className={cn(
          'flex min-w-0 flex-1 flex-col',
          own ? 'items-end' : 'items-start'
        )}
      >
        <p
          className={cn(
            'mb-1 flex items-baseline gap-2 text-xs text-muted-foreground',
            own && 'flex-row-reverse'
          )}
        >
          <strong className={cn('text-sm font-bold', nameColor(m.author.id))}>
            {own ? 'Bạn' : m.author.fullName}
          </strong>
          {formatTime(m.sentAt)}
          {m.edited && !m.deleted && <span>· đã chỉnh sửa</span>}
        </p>

        <div
          className={cn(
            'flex max-w-[85%] items-center gap-2',
            own && 'flex-row-reverse'
          )}
        >
          {m.deleted ? (
            <p className='inline-block rounded-lg border border-dashed px-3 py-2 text-sm text-subtle-foreground italic'>
              Tin nhắn đã bị xóa
            </p>
          ) : (
            <div
              className={cn(
                'inline-block min-w-0 px-4 py-2.5 text-[15px]',
                own
                  ? 'rounded-2xl rounded-tr-md bg-primary text-white'
                  : 'rounded-2xl rounded-tl-md border border-border/60 bg-card shadow-card'
              )}
            >
              {m.replyTo && (
                <p
                  className={cn(
                    'mb-1.5 rounded border-l-2 px-2 py-1 text-xs',
                    own
                      ? 'border-white/70 bg-white/15 text-white/90'
                      : 'border-primary bg-secondary text-muted-foreground'
                  )}
                >
                  <strong>{m.replyTo.authorName}</strong>:{' '}
                  <RichText
                    onDark={own}
                    gonePlan={gonePlan}
                    text={m.replyTo.text}
                  />
                </p>
              )}
              {m.text && (
                <RichText
                  onDark={own}
                  text={m.text}
                  gonePlan={gonePlan}
                  className='break-words whitespace-pre-wrap'
                />
              )}
              {!!m.attachments?.length && (
                <ul className={cn('space-y-1', m.text && 'mt-2')}>
                  {m.attachments.map(f => (
                    <li
                      key={f.id}
                      className={cn(
                        'flex items-center gap-2 rounded px-2 py-1 text-sm',
                        own ? 'bg-white/15' : 'bg-secondary'
                      )}
                    >
                      <PaperclipIcon className='size-3.5 shrink-0' />
                      {f.url.startsWith('mxc://') ? (
                        <button
                          type='button'
                          title={`Tải ${f.name}`}
                          className='min-w-0 flex-1 truncate text-left font-medium underline'
                          onClick={() => {
                            void downloadMatrixAttachment(f.url, f.name).catch(
                              () => {
                                toast.error('Chưa tải được tệp đính kèm.');
                              }
                            );
                          }}
                        >
                          {f.name}
                        </button>
                      ) : (
                        <span className='min-w-0 flex-1 truncate font-medium'>
                          {f.name}
                        </span>
                      )}
                      <span
                        className={cn(
                          'tnum shrink-0 text-xs',
                          own ? 'text-white/75' : 'text-muted-foreground'
                        )}
                      >
                        {formatBytes(f.sizeBytes)}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}

          {!m.deleted && !readOnly && (
            <div className='flex shrink-0 gap-2 text-xs text-muted-foreground opacity-0 transition-opacity group-hover/msg:opacity-100 focus-within:opacity-100'>
              <button
                onClick={() => onReply(m)}
                className='flex items-center gap-1 hover:text-foreground'
              >
                <ReplyIcon className='size-4' />
                <span className='sr-only'>Trả lời</span>
              </button>
              {/* Only the author deletes; nobody else, not even the leader (FR-56). */}
              {own && (
                <>
                  <button
                    onClick={() => setConfirmDelete(true)}
                    className='flex items-center gap-1 hover:text-destructive-text'
                  >
                    <Trash2Icon className='size-4' />
                    <span className='sr-only'>Xóa</span>
                  </button>
                </>
              )}
            </div>
          )}
        </div>
      </div>
      <ConfirmDialog
        destructive
        confirmLabel='Xóa'
        open={confirmDelete}
        title='Xóa tin nhắn?'
        pending={del.isPending}
        onOpenChange={setConfirmDelete}
        onConfirm={() =>
          del.mutate(m.id, { onSettled: () => setConfirmDelete(false) })
        }
      >
        <p>
          Tin nhắn sẽ được thay bằng dòng “Tin nhắn đã bị xóa”. Các câu trả lời
          vẫn được giữ để nhóm thấy mạch trao đổi.
        </p>
      </ConfirmDialog>
    </div>
  );
}

function PrivateRequest({
  tripId,
  message: m,
  onOpenDeclareTab,
}: MessageItemProps & {
  message: Extract<ChatMessage, { kind: 'private_request' }>;
}) {
  return (
    <div className='ml-auto w-full max-w-xl space-y-2'>
      <div className='rounded-lg border border-dashed border-private/40 bg-private-tint px-3 py-2 text-private'>
        <p className='flex items-center gap-1 text-[11px] font-bold'>
          <LockIcon className='size-3' /> Chỉ mình bạn thấy · Hỏi HarmoTrek
        </p>
        <code className='text-[13px] break-words'>{m.command}</code>
      </div>
      <div className='rounded-lg border bg-card p-3 shadow-card'>
        {m.reply.type === 'text' ? (
          <p className='flex gap-2 text-sm'>
            <SparklesIcon className='mt-0.5 size-4 shrink-0 text-primary' />
            {m.reply.text}
          </p>
        ) : (
          <DeclarationReply
            tripId={tripId}
            onEdit={onOpenDeclareTab}
            declaration={m.reply.declaration}
          />
        )}
      </div>
    </div>
  );
}

/** The review card HarmoTrek posts after "/khai-bao" (UC-05-0008 alt 1.1): same data as the tab. */
function DeclarationReply({
  tripId,
  onEdit,
  declaration,
}: {
  tripId: string;
  onEdit: () => void;
  declaration: Declaration;
}) {
  const confirm = useConfirmDeclaration(tripId);
  const [shared, setShared] = useState(declaration.shared);
  const [done, setDone] = useState(false);

  return (
    <DeclarationReview
      readOnly={done}
      shared={shared}
      declaration={declaration}
      onSharedChange={setShared}
      intro={
        <>
          <SparklesIcon className='mr-1 inline size-3.5 text-primary' />
          HarmoTrek ghi nhận yêu cầu của bạn như sau. Chọn thông tin muốn chia
          sẻ với nhóm:
        </>
      }
      actions={
        done ? (
          <p className='text-sm font-semibold text-[#15803D]'>
            Đã xác nhận. Nhóm chỉ thấy thông tin bạn chia sẻ.
          </p>
        ) : (
          <>
            <Button
              size='sm'
              disabled={confirm.isPending}
              onClick={() =>
                confirm.mutate(
                  { ...declaration, shared },
                  { onSuccess: () => setDone(true) }
                )
              }
            >
              Xác nhận
            </Button>
            <Button size='sm' onClick={onEdit} variant='outline'>
              Sửa
            </Button>
          </>
        )
      }
    />
  );
}
