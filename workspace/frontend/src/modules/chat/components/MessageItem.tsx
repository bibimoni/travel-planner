'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { Declaration } from '@/modules/declarations/types';
import type { ChatMessage, TextMessage } from '@/modules/chat/types';

import { useState } from 'react';

import {
  LockIcon,
  ReplyIcon,
  PencilIcon,
  Trash2Icon,
  SparklesIcon,
  PaperclipIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { Button } from '@/shared/components/ui/button';
import { RichText } from '@/shared/components/RichText';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { formatVnd, formatTime, formatBytes } from '@/shared/lib/format';
import { DeclarationReview } from '@/modules/declarations/components/DeclarationReview';
import { useConfirmDeclaration } from '@/modules/declarations/services/declarations.query';
import {
  useEditMessage,
  useDeleteMessage,
} from '@/modules/chat/services/chat.query';

import { PollCard } from './PollCard';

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

/** One entry of the conversation, by kind (UC-05-0006). */
export function MessageItem(props: MessageItemProps) {
  const { message: m } = props;
  switch (m.kind) {
    case 'text':
      return <TextBubble {...props} message={m} />;
    case 'event':
      return (
        <div className='group/msg flex items-center justify-center gap-2 py-1 text-center text-xs text-muted-foreground'>
          <span>{m.text}</span>
          {!props.readOnly && (
            <button
              onClick={() => props.onReply(m)}
              aria-label='Trả lời tin nhắn hệ thống'
              className='opacity-0 transition-opacity group-hover/msg:opacity-100 focus-visible:opacity-100'
            >
              <ReplyIcon className='size-3.5' />
            </button>
          )}
        </div>
      );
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
    case 'plan_kept':
      return (
        <div className='max-w-xl space-y-1.5'>
          <p className='text-xs text-muted-foreground'>
            Hệ thống · Một phương án từ{' '}
            <strong className='text-foreground'>@{m.author.fullName}</strong> đã
            được lưu
          </p>
          <div className='flex items-center gap-3 rounded-lg border bg-card p-3 shadow-card'>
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
  const edit = useEditMessage(tripId);
  const del = useDeleteMessage(tripId);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(m.text);
  const [error, setError] = useState<null | string>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const save = () => {
    // Unchanged text keeps the message as it was, with no "edited" mark.
    if (draft.trim() === m.text) return setEditing(false);
    edit.mutate(
      { id: m.id, text: draft },
      {
        onError: e => setError(ApiError.from(e).message),
        onSuccess: () => {
          setEditing(false);
          setError(null);
        },
      }
    );
  };

  return (
    <div className='group/msg flex gap-3'>
      <UserAvatar size='md' user={m.author} className='mt-0.5' />
      <div className='min-w-0 flex-1'>
        <p className='mb-0.5 flex items-baseline gap-2 text-xs text-muted-foreground'>
          <strong className='text-sm text-foreground'>
            {own ? 'Bạn' : m.author.fullName}
          </strong>
          {formatTime(m.sentAt)}
          {m.edited && !m.deleted && <span>· đã chỉnh sửa</span>}
        </p>

        {m.deleted ? (
          <p className='inline-block rounded-lg border border-dashed px-3 py-2 text-sm text-subtle-foreground italic'>
            Tin nhắn đã bị xóa
          </p>
        ) : editing ? (
          <div className='max-w-xl'>
            <textarea
              rows={2}
              autoFocus
              value={draft}
              onChange={e => setDraft(e.target.value)}
              className='w-full resize-none rounded-md border border-input bg-card p-2 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
              onKeyDown={e => {
                if (e.key === 'Enter' && !e.shiftKey) {
                  e.preventDefault();
                  save();
                }
                if (e.key === 'Escape') setEditing(false);
              }}
            />
            {error && (
              <p role='alert' className='text-xs text-destructive-text'>
                {error}
              </p>
            )}
            <div className='mt-1 flex gap-2'>
              <Button size='xs' onClick={save} disabled={edit.isPending}>
                Lưu
              </Button>
              <Button
                size='xs'
                variant='ghost'
                onClick={() => {
                  setEditing(false);
                  setDraft(m.text);
                  setError(null);
                }}
              >
                Hủy
              </Button>
            </div>
          </div>
        ) : (
          <div className='inline-block max-w-xl rounded-lg border bg-card px-3 py-2 text-[15px] shadow-card'>
            {m.replyTo && (
              <p className='mb-1.5 rounded border-l-2 border-primary bg-secondary px-2 py-1 text-xs text-muted-foreground'>
                <strong>{m.replyTo.authorName}</strong>:{' '}
                <RichText text={m.replyTo.text} />
              </p>
            )}
            {m.text && (
              <RichText
                text={m.text}
                className='break-words whitespace-pre-wrap'
              />
            )}
            {!!m.attachments?.length && (
              <ul className={cn('space-y-1', m.text && 'mt-2')}>
                {m.attachments.map(f => (
                  <li
                    key={f.id}
                    className='flex items-center gap-2 rounded bg-secondary px-2 py-1 text-sm'
                  >
                    <PaperclipIcon className='size-3.5 shrink-0' />
                    <span className='min-w-0 flex-1 truncate font-medium'>
                      {f.name}
                    </span>
                    <span className='tnum shrink-0 text-xs text-muted-foreground'>
                      {formatBytes(f.sizeBytes)}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}

        {!m.deleted && !editing && !readOnly && (
          <div className='mt-0.5 flex gap-3 text-xs text-muted-foreground opacity-0 transition-opacity group-hover/msg:opacity-100 focus-within:opacity-100'>
            <button
              onClick={() => onReply(m)}
              className='flex items-center gap-1 hover:text-foreground'
            >
              <ReplyIcon className='size-3.5' /> Trả lời
            </button>
            {/* Only the author edits or deletes; nobody else, not even the leader (FR-55, FR-56). */}
            {own && (
              <>
                <button
                  className='flex items-center gap-1 hover:text-foreground'
                  onClick={() => {
                    setDraft(m.text);
                    setEditing(true);
                  }}
                >
                  <PencilIcon className='size-3.5' /> Sửa
                </button>
                <button
                  onClick={() => setConfirmDelete(true)}
                  className='flex items-center gap-1 hover:text-destructive-text'
                >
                  <Trash2Icon className='size-3.5' /> Xóa
                </button>
              </>
            )}
          </div>
        )}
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
