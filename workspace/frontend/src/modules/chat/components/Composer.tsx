'use client';

import type { KeptPlan } from '@/modules/plans/types';
import type { TripMember } from '@/modules/trips/types';
import type { OutgoingFile } from '@/modules/chat/services/chat.api';

import { useRef, useMemo, useState } from 'react';

import {
  XIcon,
  LockIcon,
  SendIcon,
  ReplyIcon,
  PaperclipIcon,
  BarChart3Icon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatBytes } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { PLACE_REFS } from '@/modules/places/constants';
import { useSendMessage } from '@/modules/chat/services/chat.query';

export const MAX_LENGTH = 2000;
const MAX_FILE_BYTES = 25 * 1024 * 1024;
const ALLOWED =
  /^(image\/|video\/|text\/plain|application\/(pdf|msword|vnd\.openxmlformats-officedocument|vnd\.ms-excel))/;

type Suggestion = { key: string; label: string; hint?: string; markup: string };

type ComposerProps = {
  tripId: string;
  plans: KeptPlan[];
  readOnly: boolean;
  members: TripMember[];
  readOnlyReason: string;
  onOpenPoll: () => void;
  onCancelReply: () => void;
  replyTo: null | { id: string; text: string; authorName: string };
};

/**
 * Message box (UC-05-0004). Plain messages go to the whole group; a message
 * starting with "/" is a private request to HarmoTrek and is styled apart.
 * "@" members, "#" places and "!" plans insert references (UC-05-0005).
 */
export function Composer({
  plans,
  tripId,
  members,
  replyTo,
  readOnly,
  onOpenPoll,
  onCancelReply,
  readOnlyReason,
}: ComposerProps) {
  const send = useSendMessage(tripId);
  const [text, setText] = useState('');
  const [refs, setRefs] = useState<{ markup: string; display: string }[]>([]);
  const [files, setFiles] = useState<File[]>([]);
  const [notice, setNotice] = useState<null | string>(null);
  const [active, setActive] = useState(0);
  const [caret, setCaret] = useState(0);
  const area = useRef<HTMLTextAreaElement>(null);
  const picker = useRef<HTMLInputElement>(null);

  const isPrivate = text.trimStart().startsWith('/');
  const tooLong = text.length > MAX_LENGTH;

  // Token under the caret: "@ma", "#cà", "!ph".
  const token = useMemo(
    () => /(?:^|\s)([@#!])([^\s@#!]*)$/.exec(text.slice(0, caret)),
    [text, caret]
  );

  const suggestions = useMemo<Suggestion[]>(() => {
    if (!token || isPrivate) return [];
    const [, symbol, q] = token;
    const needle = q!.toLowerCase();
    if (symbol === '@') {
      return members
        .filter(m => m.user.fullName.toLowerCase().includes(needle))
        .map(m => ({
          key: m.user.id,
          label: m.user.fullName,
          markup: `@[${m.user.fullName}](user:${m.user.id})`,
        }));
    }
    if (symbol === '#') {
      return PLACE_REFS.filter(p => p.name.toLowerCase().includes(needle)).map(
        p => ({
          key: p.id,
          hint: p.hint,
          label: p.name,
          markup: `#[${p.name}](place:${p.id})`,
        })
      );
    }
    return plans
      .filter(p =>
        `phương án ${p.label} ${p.title}`.toLowerCase().includes(needle)
      )
      .map(p => ({
        key: p.id,
        hint: p.title,
        label: `Phương án ${p.label}`,
        markup: `![Phương án ${p.label}](plan:${p.id})`,
      }));
  }, [token, isPrivate, members, plans]);

  const choose = (s: Suggestion) => {
    if (!token) return;
    const symbol = token[1]!;
    const start = caret - token[0].trimStart().length;
    const display = `${symbol}${s.label}`;
    const next = `${text.slice(0, start)}${display} ${text.slice(caret)}`;
    setText(next);
    setRefs(r => [...r, { display, markup: s.markup }]);
    const pos = start + display.length + 1;
    requestAnimationFrame(() => {
      area.current?.focus();
      area.current?.setSelectionRange(pos, pos);
      setCaret(pos);
    });
  };

  const addFiles = (picked: null | FileList) => {
    if (!picked) return;
    const rejected: string[] = [];
    const ok: File[] = [];
    for (const f of Array.from(picked)) {
      if (f.size > MAX_FILE_BYTES) rejected.push(`${f.name}: quá 25 MB`);
      else if (!ALLOWED.test(f.type))
        rejected.push(`${f.name}: chỉ nhận ảnh, video, PDF, Word, Excel`);
      else ok.push(f);
    }
    setFiles(prev => [...prev, ...ok]);
    setNotice(
      rejected.length ? `Không đính kèm được. ${rejected.join('; ')}.` : null
    );
    if (picker.current) picker.current.value = '';
  };

  const canSend = (text.trim() || files.length) && !tooLong && !send.isPending;

  const submit = () => {
    if (!canSend) return; // empty text is never sent (exception flow)
    let out = text.trim();
    for (const r of refs)
      if (out.includes(r.display)) out = out.replace(r.display, r.markup);
    const attachments: OutgoingFile[] = files.map(f => ({
      name: f.name,
      mimeType: f.type,
      sizeBytes: f.size,
    }));
    send.mutate(
      { text: out, attachments, replyToId: replyTo?.id },
      {
        // The draft stays so the user can retry; the server de-duplicates nothing, so
        // the button is disabled while a send is in flight.
        onError: e =>
          setNotice(
            `${ApiError.from(e).message} Nội dung của bạn vẫn được giữ, hãy thử lại.`
          ),
        onSuccess: () => {
          setText('');
          setRefs([]);
          setFiles([]);
          setNotice(null);
          onCancelReply();
        },
      }
    );
  };

  if (readOnly) {
    return (
      <div className='border-t bg-secondary px-4 py-3 text-center text-sm text-muted-foreground'>
        <LockIcon className='mr-1.5 inline size-4' />
        {readOnlyReason}
      </div>
    );
  }

  return (
    <div className='border-t bg-card p-3'>
      {replyTo && (
        <div className='mb-2 flex items-start gap-2 rounded-md border-l-2 border-primary bg-secondary px-3 py-1.5 text-xs'>
          <ReplyIcon className='mt-0.5 size-3.5 shrink-0' />
          <span className='min-w-0 flex-1 truncate'>
            Trả lời <strong>{replyTo.authorName}</strong>: {replyTo.text}
          </span>
          <button aria-label='Bỏ trả lời' onClick={onCancelReply}>
            <XIcon className='size-4' />
          </button>
        </div>
      )}
      {files.length > 0 && (
        <ul className='mb-2 flex flex-wrap gap-2'>
          {files.map((f, i) => (
            <li
              key={`${f.name}-${i}`}
              className='flex items-center gap-1.5 rounded bg-secondary px-2 py-1 text-xs'
            >
              <PaperclipIcon className='size-3' />
              <span className='max-w-40 truncate font-medium'>{f.name}</span>
              <span className='tnum text-muted-foreground'>
                {formatBytes(f.size)}
              </span>
              <button
                aria-label={`Gỡ ${f.name}`}
                onClick={() => setFiles(files.filter((_, j) => j !== i))}
              >
                <XIcon className='size-3.5' />
              </button>
            </li>
          ))}
        </ul>
      )}
      {notice && (
        <p
          role='alert'
          className='mb-2 rounded-md bg-destructive-tint px-3 py-1.5 text-xs text-destructive-text'
        >
          {notice}
        </p>
      )}

      <div className='relative'>
        {suggestions.length > 0 && (
          <ul
            role='listbox'
            aria-label='Gợi ý'
            className='absolute bottom-full left-0 z-20 mb-1 max-h-56 w-72 overflow-y-auto rounded-md border bg-popover py-1 shadow-card-hover'
          >
            {suggestions.map((s, i) => (
              <li key={s.key} role='option' aria-selected={i === active}>
                <button
                  type='button'
                  onMouseDown={e => {
                    e.preventDefault();
                    choose(s);
                  }}
                  className={cn(
                    'flex w-full flex-col px-3 py-1.5 text-left text-sm',
                    i === active && 'bg-secondary'
                  )}
                >
                  <span className='font-semibold'>{s.label}</span>
                  {s.hint && (
                    <span className='text-xs text-muted-foreground'>
                      {s.hint}
                    </span>
                  )}
                </button>
              </li>
            ))}
          </ul>
        )}

        <div
          className={cn(
            'rounded-lg border bg-card transition-colors focus-within:ring-1',
            isPrivate
              ? 'border-private/50 bg-private-tint focus-within:ring-private'
              : 'border-input focus-within:border-brand focus-within:ring-brand'
          )}
        >
          {isPrivate && (
            <p className='flex items-center gap-1.5 px-3 pt-2 text-[11px] font-bold text-private'>
              <LockIcon className='size-3' /> Chỉ mình bạn thấy · Hỏi HarmoTrek
            </p>
          )}
          <textarea
            rows={1}
            ref={area}
            value={text}
            aria-label='Nhắn tin cho nhóm'
            onSelect={e => setCaret(e.currentTarget.selectionStart)}
            style={{ fieldSizing: 'content' } as React.CSSProperties}
            className='block max-h-36 min-h-11 w-full resize-none bg-transparent px-3 py-2.5 text-[15px] outline-none placeholder:text-subtle-foreground'
            onChange={e => {
              setText(e.target.value);
              setCaret(e.target.selectionStart);
              setActive(0);
            }}
            placeholder={
              isPrivate
                ? 'Ví dụ: /khai-bao ngân sách 800k/ngày, đi bộ tối đa 3 km, rảnh cả 2 ngày'
                : 'Nhắn tin cho nhóm…'
            }
            onKeyDown={e => {
              if (suggestions.length) {
                if (e.key === 'ArrowDown') {
                  e.preventDefault();
                  setActive(a => (a + 1) % suggestions.length);
                  return;
                }
                if (e.key === 'ArrowUp') {
                  e.preventDefault();
                  setActive(
                    a => (a - 1 + suggestions.length) % suggestions.length
                  );
                  return;
                }
                if (e.key === 'Enter' || e.key === 'Tab') {
                  e.preventDefault();
                  choose(suggestions[active]!);
                  return;
                }
                // Escape drops the symbol and goes back to plain typing (UC-05-0005 exception).
                if (e.key === 'Escape') {
                  e.preventDefault();
                  setText(
                    text.slice(0, caret - token![0].trimStart().length) +
                      text.slice(caret)
                  );
                  return;
                }
              }
              if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                submit();
              }
            }}
          />
          <div className='flex items-center gap-1 px-2 pb-2'>
            <input
              hidden
              multiple
              type='file'
              ref={picker}
              onChange={e => addFiles(e.target.files)}
            />
            <Button
              size='icon-sm'
              variant='ghost'
              aria-label='Đính kèm tệp'
              title='Đính kèm tệp (tối đa 25 MB)'
              onClick={() => picker.current?.click()}
            >
              <PaperclipIcon />
            </Button>
            <Button
              size='icon-sm'
              variant='ghost'
              onClick={onOpenPoll}
              title='Tạo bình chọn'
              aria-label='Tạo bình chọn'
            >
              <BarChart3Icon />
            </Button>
            <span className='ml-1 hidden min-w-0 flex-wrap gap-x-1 gap-y-0.5 text-xs text-muted-foreground sm:flex'>
              {[
                ['/', 'hỏi HarmoTrek riêng'],
                ['@', 'thành viên'],
                ['#', 'địa điểm'],
                ['!', 'phương án'],
              ].map(([k, v]) => (
                <button
                  key={k}
                  type='button'
                  className='rounded px-1.5 py-0.5 whitespace-nowrap hover:bg-secondary'
                  onClick={() => {
                    setText(t =>
                      t && !t.endsWith(' ') ? `${t} ${k}` : `${t}${k}`
                    );
                    area.current?.focus();
                  }}
                >
                  <kbd className='font-bold text-foreground'>{k}</kbd> {v}
                </button>
              ))}
            </span>
            {text.length > MAX_LENGTH * 0.9 && (
              <span
                className={cn(
                  'tnum ml-auto text-xs',
                  tooLong
                    ? 'font-bold text-destructive-text'
                    : 'text-muted-foreground'
                )}
              >
                {text.length}/{MAX_LENGTH}
              </span>
            )}
            <Button
              size='icon-sm'
              aria-label='Gửi'
              onClick={submit}
              disabled={!canSend}
              className={cn(text.length <= MAX_LENGTH * 0.9 && 'ml-auto')}
            >
              <SendIcon />
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}
