'use client';

import type { TripMember } from '@/modules/trips/types';
import type { ChatPlanReference } from '@/modules/chat/types';

import { useRef, useMemo, useState } from 'react';

import {
  XIcon,
  LockIcon,
  SendIcon,
  RouteIcon,
  ReplyIcon,
  MapPinIcon,
  AtSignIcon,
  SparklesIcon,
  PaperclipIcon,
  BarChart3Icon,
  SquareSlashIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatBytes } from '@/shared/lib/format';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { PLACE_REFS } from '@/modules/places/constants';
import { useSendMessage } from '@/modules/chat/services/chat.query';
import {
  AI_MENTION,
  useAskAssistant,
} from '@/modules/chat/hooks/useAskAssistant';

export const MAX_LENGTH = 2000;
const MAX_FILE_BYTES = 25 * 1024 * 1024;
// png, jpeg, webp, pdf, docx, xlsx, mp4 and mov (UC-05-0017).
const ALLOWED = [
  'image/png',
  'image/jpeg',
  'image/webp',
  'application/pdf',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  'video/mp4',
  'video/quicktime',
];

type Suggestion = { key: string; label: string; hint?: string; markup: string };

/** What "/" offers; each one types its symbol so the matching list opens. */
const COMMANDS = [
  {
    symbol: '@',
    Icon: AtSignIcon,
    label: 'Nhắc thành viên',
    hint: 'Gắn một người hoặc hỏi HarmoTrek AI',
  },
  {
    symbol: '#',
    Icon: MapPinIcon,
    label: 'Gắn địa điểm',
    hint: 'Chèn một địa điểm vào tin nhắn',
  },
  {
    symbol: '!',
    Icon: RouteIcon,
    label: 'Gắn phương án',
    hint: 'Nhắc tới một phương án đã giữ',
  },
];

type ComposerProps = {
  tripId: string;
  readOnly: boolean;
  members: TripMember[];
  readOnlyReason: string;
  onOpenPoll: () => void;
  onCancelReply: () => void;
  plans: ChatPlanReference[];
  replyTo: null | { id: string; text: string; authorName: string };
};

/**
 * Message box for the group conversation (UC-05-0004).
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
  const assistant = useAskAssistant(tripId);
  const canAsk = isGinTripId(tripId);
  const [menuOpen, setMenuOpen] = useState(false);
  const [text, setText] = useState('');
  const [refs, setRefs] = useState<{ markup: string; display: string }[]>([]);
  const [files, setFiles] = useState<File[]>([]);
  const [notice, setNotice] = useState<null | string>(null);
  const [active, setActive] = useState(0);
  const [caret, setCaret] = useState(0);
  const area = useRef<HTMLTextAreaElement>(null);
  const picker = useRef<HTMLInputElement>(null);

  const tooLong = text.length > MAX_LENGTH;

  // Token under the caret: "@ma", "#cà", "!ph".
  const token = useMemo(
    () => /(?:^|\s)([@#!])([^\s@#!]*)$/.exec(text.slice(0, caret)),
    [text, caret]
  );

  // "/" typed at the start of a word opens the same menu as the button.
  const slash = /(?:^|\s)\/$/.test(text.slice(0, caret));

  const runCommand = (symbol: string) => {
    const at = slash ? caret - 1 : caret;
    const before = text.slice(0, at);
    const insert = before && !/\s$/.test(before) ? ` ${symbol}` : symbol;
    const pos = before.length + insert.length;
    setText(before + insert + text.slice(caret));
    setMenuOpen(false);
    setActive(0);
    requestAnimationFrame(() => {
      area.current?.focus();
      area.current?.setSelectionRange(pos, pos);
      setCaret(pos);
    });
  };

  const suggestions = useMemo<Suggestion[]>(() => {
    if (!token) return [];
    const [, symbol, q] = token;
    const needle = q!.toLowerCase();
    if (symbol === '@') {
      const ai = {
        markup: AI_MENTION,
        key: 'harmotrek-ai',
        label: AI_MENTION.slice(1),
        hint: 'Trợ lý trả lời ngay trong nhóm',
      };
      return [
        ...(canAsk && ai.label.toLowerCase().includes(needle) ? [ai] : []),
        ...members
          .filter(m => m.user.fullName.toLowerCase().includes(needle))
          .map(m => ({
            key: m.user.id,
            label: m.user.fullName,
            markup: `@[${m.user.fullName}](user:${m.user.id})`,
          })),
      ];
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
        `phương án ${p.label ?? ''} ${p.title}`.toLowerCase().includes(needle)
      )
      .map(p => {
        const label = p.label ? `Phương án ${p.label}` : p.title;
        return {
          label,
          key: p.id,
          hint: p.label ? p.title : undefined,
          markup: `![${label}](plan:${p.id})`,
        };
      });
  }, [token, members, plans, canAsk]);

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
      else if (!ALLOWED.includes(f.type))
        rejected.push(
          `${f.name}: chỉ nhận png, jpeg, webp, pdf, docx, xlsx, mp4, mov`
        );
      else ok.push(f);
    }
    setFiles(prev => [...prev, ...ok]);
    setNotice(
      rejected.length ? `Không đính kèm được. ${rejected.join('; ')}.` : null
    );
    if (picker.current) picker.current.value = '';
  };

  const canSend = (text.trim() || files.length) && !tooLong && !send.isPending;
  const sendAttempt = useRef<{ id: string; signature: string }>(null);

  const submit = () => {
    if (!canSend) return; // empty text is never sent (exception flow)
    let out = text.trim();
    for (const r of refs)
      if (out.includes(r.display)) out = out.replace(r.display, r.markup);
    const signature = JSON.stringify([
      out,
      replyTo?.id,
      files.map(file => [file.name, file.type, file.size, file.lastModified]),
    ]);
    if (sendAttempt.current?.signature !== signature) {
      sendAttempt.current = { signature, id: crypto.randomUUID() };
    }
    send.mutate(
      {
        files,
        text: out,
        replyToId: replyTo?.id,
        transactionId: sendAttempt.current.id,
      },
      {
        // Keep the draft and Matrix transaction ID until the send succeeds.
        onError: e =>
          setNotice(
            `${ApiError.from(e).message} Nội dung của bạn vẫn được giữ, hãy thử lại.`
          ),
        onSuccess: () => {
          if (canAsk && out.includes(AI_MENTION)) {
            const question = out.replace(AI_MENTION, '').trim();
            if (question) void assistant.ask(question);
          }
          setText('');
          setRefs([]);
          setFiles([]);
          setNotice(null);
          sendAttempt.current = null;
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

      {(assistant.asking || assistant.error) && (
        <p
          role='status'
          className='mb-2 flex items-center gap-1.5 px-1 text-xs text-muted-foreground'
        >
          <SparklesIcon className='size-3.5 text-primary' />
          {assistant.asking ? 'HarmoTrek AI đang suy nghĩ…' : assistant.error}
        </p>
      )}

      <div className='relative'>
        {(menuOpen || slash) && (
          <ul
            role='menu'
            aria-label='Lệnh'
            onMouseEnter={() => setMenuOpen(true)}
            onMouseLeave={() => setMenuOpen(false)}
            className='absolute bottom-full left-0 z-20 w-80 rounded-md border bg-popover py-1 shadow-card-hover'
          >
            {COMMANDS.map(({ Icon, hint, label, symbol }, i) => (
              <li role='none' key={symbol}>
                <button
                  type='button'
                  role='menuitem'
                  onClick={() => runCommand(symbol)}
                  onMouseDown={e => e.preventDefault()}
                  className={cn(
                    'flex w-full items-center gap-3 px-3 py-2 text-left hover:bg-secondary',
                    slash && i === active && 'bg-secondary'
                  )}
                >
                  <span className='grid size-8 shrink-0 place-items-center rounded-full bg-primary/10 text-primary'>
                    <Icon className='size-4' />
                  </span>
                  <span className='min-w-0'>
                    <span className='block text-sm font-semibold'>
                      {label}{' '}
                      <kbd className='text-muted-foreground'>{symbol}</kbd>
                    </span>
                    <span className='block text-xs text-muted-foreground'>
                      {hint}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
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

        <div className='rounded-lg border border-input bg-card transition-colors focus-within:border-brand focus-within:ring-1 focus-within:ring-brand'>
          <textarea
            rows={1}
            ref={area}
            value={text}
            aria-label='Nhắn tin cho nhóm'
            placeholder='Nhắn tin cho nhóm…'
            onSelect={e => setCaret(e.currentTarget.selectionStart)}
            style={{ fieldSizing: 'content' } as React.CSSProperties}
            className='block max-h-36 min-h-11 w-full resize-none bg-transparent px-3 py-2.5 text-[15px] outline-none placeholder:text-subtle-foreground'
            onChange={e => {
              setText(e.target.value);
              setCaret(e.target.selectionStart);
              setActive(0);
            }}
            onKeyDown={e => {
              if (slash) {
                const step = e.key === 'ArrowDown' ? 1 : -1;
                if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                  e.preventDefault();
                  setActive(
                    a => (a + step + COMMANDS.length) % COMMANDS.length
                  );
                  return;
                }
                if (e.key === 'Enter' || e.key === 'Tab') {
                  e.preventDefault();
                  runCommand(COMMANDS[active % COMMANDS.length]!.symbol);
                  return;
                }
              }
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
              accept={ALLOWED.join()}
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
            <Button
              size='icon-sm'
              variant='ghost'
              aria-label='Lệnh'
              aria-haspopup='menu'
              aria-expanded={menuOpen}
              onBlur={() => setMenuOpen(false)}
              onClick={() => setMenuOpen(o => !o)}
              onMouseEnter={() => setMenuOpen(true)}
              title='Nhắc, gắn địa điểm, phương án (/)'
            >
              <SquareSlashIcon />
            </Button>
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
