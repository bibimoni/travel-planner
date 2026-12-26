'use client';

import { useRef, useState } from 'react';

import Image from 'next/image';
import { ArrowRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';
import { useQuickCreateTrip } from '@/modules/trips/services/trips.query';
import { destinationPhoto } from '@/modules/trips/components/coverFallback';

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
  const field = useRef<HTMLInputElement>(null);
  const create = useQuickCreateTrip();

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    const text = idea.trim();
    // Blank content creates nothing (exception flow at step 1).
    if (!text) return field.current?.focus();
    create.mutate(text);
  };

  const ideas = (
    <ul className='flex flex-wrap gap-2'>
      {suggestions.map(s => {
        const photo = destinationPhoto(s);
        return (
          // On phones the short form keeps to two ideas.
          <li key={s} className={cn(compact && 'max-sm:nth-[n+3]:hidden')}>
            <button
              type='button'
              onClick={() => {
                setIdea(s);
                field.current?.focus();
              }}
              className={cn(
                'flex h-11 items-center gap-2 rounded-full border bg-card pr-4 text-sm font-medium text-foreground transition-colors outline-none hover:border-primary hover:bg-primary-tint-soft focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2',
                photo ? 'pl-1' : 'pl-4'
              )}
            >
              {photo && (
                <Image
                  alt=''
                  width={36}
                  src={photo}
                  height={36}
                  className='size-9 rounded-full object-cover'
                />
              )}
              {s}
            </button>
          </li>
        );
      })}
    </ul>
  );

  const button = (
    <Button
      type='submit'
      disabled={create.isPending}
      size={compact ? 'lg' : 'xl'}
      variant={compact ? 'default' : 'kinetic'}
      className={cn(!compact && 'bg-kinetic-hover hover:bg-kinetic-text')}
    >
      {create.isPending ? (
        'Đang tạo…'
      ) : (
        <>
          Tạo chuyến đi <ArrowRightIcon />
        </>
      )}
    </Button>
  );

  if (compact) {
    return (
      <form onSubmit={submit} className='space-y-3 p-1 md:p-2'>
        <div className='flex flex-wrap items-baseline justify-between gap-x-4'>
          <label htmlFor='quick-idea' className='text-lg font-bold'>
            Đi đâu tiếp theo?
          </label>
          <button
            type='button'
            onClick={onOpenForm}
            className='min-h-11 rounded-sm text-sm font-bold text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-primary'
          >
            Tạo bằng biểu mẫu
          </button>
        </div>
        <div className='flex flex-col gap-2 sm:flex-row'>
          <input
            ref={field}
            value={idea}
            id='quick-idea'
            maxLength={200}
            onChange={e => setIdea(e.target.value)}
            placeholder='Ví dụ: Đà Lạt 3 ngày 2 đêm'
            className='h-11 min-w-0 shrink-0 rounded-md sm:flex-1 border border-input bg-background px-3 text-base outline-none placeholder:text-subtle-foreground focus-visible:border-primary focus-visible:ring-1 focus-visible:ring-primary'
          />
          {button}
        </div>
        {ideas}
      </form>
    );
  }

  return (
    <form data-tour='hero' onSubmit={submit}>
      <h1 className='text-[34px] leading-[1.05] font-bold tracking-[-0.04em] text-balance md:text-[52px]'>
        Cuối tuần này, nhóm mình muốn
      </h1>
      <input
        ref={field}
        value={idea}
        maxLength={200}
        aria-label='Ý tưởng chuyến đi'
        onChange={e => setIdea(e.target.value)}
        placeholder={suggestions[0] ?? 'Đà Lạt 3 ngày 2 đêm'}
        className='mt-3 w-full border-b-[3px] border-[#FDE68A] bg-transparent pb-1 text-[30px] leading-tight font-bold tracking-[-0.03em] text-[#FDE68A] caret-white outline-none placeholder:font-medium placeholder:text-white/75 focus-visible:border-white md:text-[52px]'
      />
      <div className='mt-5'>{ideas}</div>
      <div className='mt-6 flex flex-wrap items-center gap-x-5 gap-y-3'>
        {button}
        <p className='text-sm text-white/90'>
          Muốn đặt tên, chọn ngày và mời bạn trước?{' '}
          <button
            type='button'
            onClick={onOpenForm}
            className='min-h-11 rounded-sm font-bold text-white underline outline-none focus-visible:ring-2 focus-visible:ring-white'
          >
            Tạo bằng biểu mẫu
          </button>
        </p>
      </div>
    </form>
  );
}
