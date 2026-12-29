import type { StopDiff } from '@/modules/tracking/stopDiff';
import type { AdjustmentChange } from '@/modules/tracking/types';

import {
  PlusIcon,
  ClockIcon,
  MinusIcon,
  WalletIcon,
  TriangleAlertIcon,
  ArrowLeftRightIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { formatVnd } from '@/shared/lib/format';

const MARK = {
  add: { word: 'Thêm', Icon: PlusIcon, className: 'text-primary' },
  move: { word: 'Dời giờ', Icon: ClockIcon, className: 'text-ink' },
  replace: { word: 'Đổi', className: 'text-ink', Icon: ArrowLeftRightIcon },
  remove: {
    word: 'Bỏ',
    Icon: MinusIcon,
    className: 'text-destructive-text',
  },
  warning: {
    word: 'Lưu ý',
    Icon: TriangleAlertIcon,
    className: 'text-warning-text',
  },
};

const costText = (vnd: number) =>
  vnd
    ? `Chi phí dự kiến ${vnd > 0 ? '+' : '−'}${formatVnd(Math.abs(vnd))}`
    : 'Không đổi chi phí';

/**
 * What a proposal changes in the lịch trình in force. Only a stop that is
 * really dropped is struck through. Without `diff`, the server's own words.
 */
export function ChangeList({
  diff,
  changes,
}: {
  diff?: StopDiff;
  changes: AdjustmentChange[];
}) {
  const compared = !!diff?.changes.length;
  // The comparison only knows the stops, so the server's warnings stay beside it.
  const words = compared ? changes.filter(c => c.kind === 'warning') : changes;
  return (
    <ul
      className='space-y-1.5 text-sm'
      aria-label='Khác biệt với lịch hiện hành'
    >
      {diff?.changes.map(c => (
        <Row kind={c.kind} key={`${c.kind}-${c.name}-${c.time}`}>
          <span className={cn(c.kind === 'remove' && 'line-through')}>
            <span className='tnum'>
              {c.was ? `${c.was} → ${c.time}` : c.time}
            </span>{' '}
            {c.name}
          </span>
        </Row>
      ))}
      {words.map(c => (
        <Row key={c.text} kind={c.kind}>
          {c.text}
        </Row>
      ))}
      {diff && (
        <li className='flex gap-2 text-muted-foreground'>
          <WalletIcon aria-hidden className='mt-0.5 size-4 shrink-0' />
          {costText(diff.costDelta)}
        </li>
      )}
    </ul>
  );
}

function Row({
  kind,
  children,
}: {
  kind: keyof typeof MARK;
  children: React.ReactNode;
}) {
  const { Icon, word, className } = MARK[kind];
  return (
    <li className={cn('flex gap-2 font-medium', className)}>
      <Icon aria-hidden className='mt-0.5 size-4 shrink-0' />
      <span className='sr-only'>{word}: </span>
      <span className='min-w-0'>{children}</span>
    </li>
  );
}
