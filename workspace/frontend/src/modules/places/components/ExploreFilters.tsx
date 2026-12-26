import type { OpenAt, SortBy, ExploreFilter } from '../exploreFilter';

import { LayoutGridIcon, BookmarkCheckIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { categoryLabel } from '@/modules/assistant-mock/planView';
import {
  Select,
  SelectItem,
  SelectValue,
  SelectContent,
  SelectTrigger,
} from '@/shared/components/ui/select';

import { CategoryMark } from './CategoryMark';

const OPEN_AT: [OpenAt, string][] = [
  ['any', 'Mọi giờ mở cửa'],
  ['morning', 'Mở buổi sáng'],
  ['afternoon', 'Mở buổi chiều'],
  ['evening', 'Mở buổi tối'],
];
const SORT_BY: [SortBy, string][] = [
  ['near', 'Gần Hồ Gươm'],
  ['short', 'Tham quan nhanh'],
  ['name', 'Tên A – Z'],
];

function Choice<T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  value: T;
  label: string;
  options: [T, string][];
  onChange: (value: T) => void;
}) {
  return (
    <Select value={value} onValueChange={v => onChange(v as T)}>
      <SelectTrigger
        aria-label={label}
        className='w-full min-w-0 bg-card data-[size=default]:h-11'
      >
        <SelectValue />
      </SelectTrigger>
      <SelectContent position='popper'>
        {options.map(([v, text]) => (
          <SelectItem key={v} value={v} className='min-h-11'>
            {text}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}

/** Kind of place first, then when it is open and in which order to read. */
export function ExploreFilters({
  counts,
  filter,
  chosen,
  onChange,
}: {
  /** Places I chose for the trip; left out when no trip is open. */
  chosen?: number;
  filter: ExploreFilter;
  /** How many places each kind has under the other conditions. */
  counts: [category: string, count: number][];
  onChange: (change: Partial<ExploreFilter>) => void;
}) {
  const total = counts.reduce((sum, [, n]) => sum + n, 0);
  const tile = (category: null | string, count: number) => {
    const active = filter.category === category;
    return (
      <button
        type='button'
        aria-pressed={active}
        key={category ?? 'all'}
        onClick={() => onChange({ category })}
        className={cn(
          'flex min-w-0 flex-col items-center gap-1 rounded-lg border px-1 py-2 text-center text-xs leading-tight transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
          active
            ? 'border-primary bg-primary-tint-soft font-bold text-primary-hover'
            : 'border-transparent font-medium hover:bg-secondary'
        )}
      >
        {category === null ? (
          <span className='grid size-9 place-items-center rounded-lg bg-ink text-white'>
            <LayoutGridIcon aria-hidden className='size-5' />
          </span>
        ) : (
          <CategoryMark className='size-9' category={category} />
        )}
        <span className='flex min-h-[2lh] items-center'>
          {category === null ? 'Tất cả' : categoryLabel(category) || 'Khác'}
        </span>
        <span className='tnum font-normal text-muted-foreground'>{count}</span>
      </button>
    );
  };

  return (
    <div className='space-y-2 border-b p-3'>
      <div
        role='group'
        aria-label='Loại địa điểm'
        className='grid auto-cols-fr grid-flow-col gap-1'
      >
        {tile(null, total)}
        {counts.map(([category, n]) => tile(category, n))}
      </div>
      <div className='grid grid-cols-2 gap-2'>
        <Choice
          options={OPEN_AT}
          value={filter.openAt}
          label='Giờ mở cửa (ước tính)'
          onChange={openAt => onChange({ openAt })}
        />
        <Choice
          label='Sắp xếp'
          options={SORT_BY}
          value={filter.sort}
          onChange={sort => onChange({ sort })}
        />
      </div>
      {(!!chosen || filter.mine) && (
        <button
          type='button'
          aria-pressed={filter.mine}
          onClick={() => onChange({ mine: !filter.mine })}
          className={cn(
            'flex h-11 w-full items-center justify-center gap-2 rounded-md border text-sm font-semibold transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
            filter.mine
              ? 'border-primary bg-primary-tint-soft text-primary-hover'
              : 'border-input hover:border-primary'
          )}
        >
          <BookmarkCheckIcon className='size-4' /> Chỉ hiện địa điểm bạn đã chọn
          <span className='tnum'>({chosen ?? 0})</span>
        </button>
      )}
    </div>
  );
}
