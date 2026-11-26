'use client';

import type {
  ReferenceFilters,
  ReferenceTripCard,
} from '@/modules/community/types';

import { useMemo } from 'react';

import { XIcon, CheckIcon, SearchIcon, ChevronDownIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/shared/components/ui/popover';

import { THEMES, DURATIONS, THEME_LABEL } from '../constants';

type Props = {
  resultCount?: number;
  value: ReferenceFilters;
  /** Unfiltered list, for destinations and their counts. */
  all: ReferenceTripCard[];
  onChange: (f: ReferenceFilters) => void;
};

/** A group button that opens its options; shows how many are picked. */
function Group({
  label,
  count,
  children,
  width = 'w-72',
}: {
  label: string;
  count: number;
  width?: string;
  children: React.ReactNode;
}) {
  return (
    <Popover>
      <PopoverTrigger
        className={cn(
          'flex h-10 shrink-0 items-center gap-1.5 rounded-full border px-4 text-sm font-semibold transition-colors data-[state=open]:border-primary',
          count
            ? 'border-primary bg-primary-tint-soft text-primary'
            : 'border-input bg-card hover:border-primary'
        )}
      >
        {label}
        {count > 0 && (
          <span className='grid size-5 place-items-center rounded-full bg-primary text-[11px] text-white'>
            {count}
          </span>
        )}
        <ChevronDownIcon className='size-4 opacity-70' />
      </PopoverTrigger>
      <PopoverContent align='start' className={cn('p-2', width)}>
        {children}
      </PopoverContent>
    </Popover>
  );
}

function Option({
  on,
  dot,
  hint,
  label,
  radio,
  onClick,
}: {
  on: boolean;
  dot?: string;
  label: string;
  hint?: string;
  radio?: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type='button'
      aria-checked={on}
      onClick={onClick}
      role={radio ? 'radio' : 'checkbox'}
      className={cn(
        'flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-sm hover:bg-secondary',
        on && 'font-semibold'
      )}
    >
      <span
        className={cn(
          'grid size-4 shrink-0 place-items-center border-2',
          radio ? 'rounded-full' : 'rounded',
          on ? 'border-primary bg-primary text-white' : 'border-input'
        )}
      >
        {on && <CheckIcon className='size-3' />}
      </span>
      {dot && (
        <span
          aria-hidden
          style={{ background: dot }}
          className='size-2 shrink-0 rounded-full'
        />
      )}
      <span className='min-w-0 flex-1 truncate'>{label}</span>
      {hint && (
        <span className='tnum text-xs text-muted-foreground'>{hint}</span>
      )}
    </button>
  );
}

/**
 * Filters of the reference list (UC-09-0004 step 3), grouped: destination,
 * duration and theme. Places are found through the search box, which also
 * matches stop names. Active filters are listed below as removable chips.
 */
export function ReferenceFilterBar({
  all,
  value: f,
  onChange,
  resultCount,
}: Props) {
  const set = (patch: Partial<ReferenceFilters>) =>
    onChange({ ...f, ...patch });
  const toggle = <T,>(list: T[] | undefined, v: T) =>
    list?.includes(v) ? list.filter(x => x !== v) : [...(list ?? []), v];

  const locations = useMemo(() => {
    const m = new Map<string, number>();
    all.forEach(
      r => r.location && m.set(r.location, (m.get(r.location) ?? 0) + 1)
    );
    return [...m.entries()].sort((a, b) => b[1] - a[1]);
  }, [all]);

  const active: { key: string; label: string; clear: () => void }[] = [
    ...(f.location
      ? [
          {
            key: 'loc',
            label: f.location,
            clear: () => set({ location: undefined }),
          },
        ]
      : []),
    ...(f.duration
      ? [
          {
            key: 'dur',
            clear: () => set({ duration: undefined }),
            label: DURATIONS.find(d => d.value === f.duration)!.label,
          },
        ]
      : []),
    ...(f.themes ?? []).map(t => ({
      key: `t-${t}`,
      label: THEME_LABEL[t],
      clear: () => set({ themes: f.themes!.filter(x => x !== t) }),
    })),
  ];

  return (
    <div className='space-y-3 rounded-xl bg-card p-3 shadow-panel'>
      <div className='flex flex-wrap items-center gap-2'>
        <div className='relative min-w-60 flex-1'>
          <SearchIcon className='absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-subtle-foreground' />
          <input
            value={f.q ?? ''}
            aria-label='Tìm chuyến đi tham khảo'
            onChange={e => set({ q: e.target.value })}
            placeholder='Tìm theo tên chuyến đi hoặc địa điểm'
            className='h-10 w-full rounded-full border border-input bg-background pr-3 pl-10 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
          />
        </div>

        <Group width='w-64' label='Điểm đến' count={f.location ? 1 : 0}>
          <div role='radiogroup' aria-label='Điểm đến'>
            <Option
              radio
              label='Mọi nơi'
              on={!f.location}
              hint={String(all.length)}
              onClick={() => set({ location: undefined })}
            />
            {locations.map(([loc, n]) => (
              <Option
                radio
                key={loc}
                label={loc}
                hint={String(n)}
                on={f.location === loc}
                onClick={() => set({ location: loc })}
              />
            ))}
          </div>
        </Group>

        <Group width='w-56' label='Thời lượng' count={f.duration ? 1 : 0}>
          <div role='radiogroup' aria-label='Thời lượng'>
            <Option
              radio
              label='Bất kỳ'
              on={!f.duration}
              onClick={() => set({ duration: undefined })}
            />
            {DURATIONS.map(d => (
              <Option
                radio
                key={d.value}
                label={d.label}
                on={f.duration === d.value}
                onClick={() => set({ duration: d.value })}
              />
            ))}
          </div>
        </Group>

        <Group width='w-56' label='Chủ đề' count={f.themes?.length ?? 0}>
          {THEMES.map(t => (
            <Option
              key={t.value}
              label={t.label}
              on={!!f.themes?.includes(t.value)}
              onClick={() => set({ themes: toggle(f.themes, t.value) })}
            />
          ))}
        </Group>
      </div>

      {(active.length > 0 || resultCount !== undefined) && (
        <div className='flex flex-wrap items-center gap-2 text-sm'>
          {resultCount !== undefined && (
            <span className='tnum font-semibold'>{resultCount} chuyến đi</span>
          )}
          {active.map(a => (
            <button
              key={a.key}
              type='button'
              onClick={a.clear}
              aria-label={`Bỏ lọc ${a.label}`}
              className='inline-flex items-center gap-1 rounded-full bg-primary-tint-soft py-1 pr-2 pl-3 font-semibold text-primary hover:bg-primary-tint'
            >
              {a.label} <XIcon className='size-3.5' />
            </button>
          ))}
          {active.length > 0 && (
            <button
              type='button'
              onClick={() => onChange({ q: f.q })}
              className='font-semibold text-muted-foreground hover:text-foreground hover:underline'
            >
              Xóa tất cả
            </button>
          )}
        </div>
      )}
    </div>
  );
}
