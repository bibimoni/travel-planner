'use client';

import { useState } from 'react';

import { ArrowRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';
import { useQuickCreateTrip } from '@/modules/trips/services/trips.query';

type QuickCreateProps = {
  /** One-line version under the next-task card. */
  compact?: boolean;
  suggestions: string[];
  /** Opens the full form (UC-05-0002). */
  onOpenForm: () => void;
};

/**
 * UC-05-0001: type where to go, get a new trip of that name, even if another
 * trip is already called so.
 */
export function QuickCreate({
  compact,
  onOpenForm,
  suggestions,
}: QuickCreateProps) {
  const [idea, setIdea] = useState('');
  const create = useQuickCreateTrip();

  const text = idea.trim();
  const submit = () => {
    // Blank content creates nothing (exception flow at step 1).
    if (!text) return;
    create.mutate(text);
  };

  const input = (
    <input
      value={idea}
      maxLength={200}
      aria-label='Ý tưởng chuyến đi'
      onChange={e => setIdea(e.target.value)}
      onKeyDown={e => e.key === 'Enter' && submit()}
      placeholder={
        compact
          ? 'tạo chuyến đi mới, ví dụ: Đà Lạt 3 ngày 2 đêm'
          : (suggestions[0] ?? 'Đà Lạt 3 ngày 2 đêm')
      }
      className={cn(
        'min-w-0 flex-1 bg-transparent outline-none placeholder:text-subtle-foreground',
        compact
          ? 'px-3'
          : 'border-b-[3px] border-primary pb-1 text-[34px] leading-tight font-bold tracking-[-0.03em] md:text-[52px]'
      )}
    />
  );

  if (compact) {
    return (
      <div>
        <div className='flex flex-wrap items-center gap-3'>
          <span className='text-sm text-muted-foreground'>Hoặc</span>
          <div className='flex min-w-0 flex-1 items-center rounded-md border border-input bg-card p-1 focus-within:border-brand focus-within:ring-1 focus-within:ring-brand sm:min-w-[320px]'>
            {input}
            <Button
              size='sm'
              onClick={submit}
              disabled={!text || create.isPending}
            >
              Tạo
            </Button>
          </div>
          <button
            onClick={onOpenForm}
            className='text-sm font-bold text-primary hover:underline'
          >
            Đặt tên và mời bạn
          </button>
        </div>
      </div>
    );
  }

  return (
    <div data-tour='hero'>
      <h2 className='text-[34px] leading-[1.05] font-bold tracking-[-0.04em] md:text-[52px]'>
        Cuối tuần này, nhóm mình muốn
      </h2>
      <div className='mt-2 flex items-end'>{input}</div>
      <div className='mt-5 flex flex-wrap gap-2'>
        {suggestions.map(s => (
          <button
            key={s}
            type='button'
            onClick={() => setIdea(s)}
            className='rounded-full border border-input bg-card px-3.5 py-1.5 text-sm font-medium transition-colors hover:border-primary hover:bg-primary-tint-soft'
          >
            {s}
          </button>
        ))}
      </div>
      <div className='mt-6 flex flex-wrap items-center gap-x-5 gap-y-3'>
        <Button size='xl' onClick={submit} disabled={!text || create.isPending}>
          {create.isPending ? (
            'Đang tạo…'
          ) : (
            <>
              Tạo chuyến đi <ArrowRightIcon />
            </>
          )}
        </Button>
        <p className='text-sm text-muted-foreground'>
          Muốn đặt tên, chọn ngày và mời bạn trước?{' '}
          <button
            onClick={onOpenForm}
            className='font-bold text-primary underline'
          >
            Tạo bằng biểu mẫu
          </button>
        </p>
      </div>
    </div>
  );
}
