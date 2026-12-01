'use client';

import Image from 'next/image';
import { CheckIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

type ImageChoiceTileProps = {
  label: string;
  image: string;
  selected: boolean;
  onToggle: () => void;
  /** `photo`: label on the photo (onboarding). `card`: label under it (profile). */
  variant?: 'card' | 'photo';
};

/** Multi-select photo tile (frames onb-q1, onb-q2, prof-pref). */
export function ImageChoiceTile({
  label,
  image,
  selected,
  onToggle,
  variant = 'photo',
}: ImageChoiceTileProps) {
  const check = (
    <span
      aria-hidden
      className={cn(
        'grid size-7 shrink-0 place-items-center rounded-full border-2 transition-colors',
        selected
          ? 'border-white bg-primary text-white'
          : variant === 'photo'
            ? 'border-white/80 bg-ink/20 text-transparent'
            : 'border-input bg-card text-transparent'
      )}
    >
      <CheckIcon className='size-4' />
    </span>
  );

  return (
    <button
      type='button'
      onClick={onToggle}
      aria-pressed={selected}
      className={cn(
        'group/tile relative overflow-hidden rounded-lg border-2 bg-card text-left transition-[border-color,box-shadow,translate] duration-200 outline-none hover:-translate-y-0.5 hover:shadow-card-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2',
        selected
          ? 'border-primary shadow-card'
          : 'border-transparent shadow-card',
        variant === 'photo' ? 'aspect-[4/5]' : 'flex flex-col'
      )}
    >
      <span
        className={cn(
          'relative block',
          variant === 'photo' ? 'absolute inset-0' : 'aspect-[16/10]'
        )}
      >
        <Image
          fill
          alt=''
          src={image}
          sizes='(min-width: 768px) 240px, 45vw'
          className='object-cover transition-transform duration-500 group-hover/tile:scale-[1.04]'
        />
        {variant === 'photo' && (
          <span className='absolute inset-0 bg-[linear-gradient(rgba(8,18,38,0)_45%,rgba(8,18,38,0.8))]' />
        )}
      </span>
      {variant === 'photo' ? (
        <>
          <span className='absolute top-3 right-3'>{check}</span>
          <span className='absolute inset-x-4 bottom-4 text-[17px] leading-tight font-bold text-white'>
            {label}
          </span>
        </>
      ) : (
        <span className='flex items-center justify-between gap-2 px-3 py-2.5 text-sm leading-tight font-semibold'>
          {label}
          {check}
        </span>
      )}
    </button>
  );
}
