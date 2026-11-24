'use client';

import { CheckIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

type ChoiceChipProps = {
  selected: boolean;
  className?: string;
  disabled?: boolean;
  onToggle: () => void;
  children: React.ReactNode;
};

/** Constraint / filter chip (DESIGN.md "Chips & Badges"). */
export function ChoiceChip({
  selected,
  onToggle,
  children,
  disabled,
  className,
}: ChoiceChipProps) {
  return (
    <button
      type='button'
      onClick={onToggle}
      disabled={disabled}
      aria-pressed={selected}
      className={cn(
        'inline-flex h-10 items-center gap-1.5 rounded-full border px-4 text-sm font-medium transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50',
        selected
          ? 'border-primary bg-primary text-primary-foreground'
          : 'border-input bg-card text-foreground hover:border-primary hover:bg-primary-tint-soft',
        className
      )}
    >
      {selected && <CheckIcon className='size-4' />}
      {children}
    </button>
  );
}

type ChoiceCardProps = {
  hint?: string;
  label: string;
  selected: boolean;
  className?: string;
  onSelect: () => void;
};

/** Large radio card used for single-choice questions. */
export function ChoiceCard({
  hint,
  label,
  selected,
  onSelect,
  className,
}: ChoiceCardProps) {
  return (
    <button
      role='radio'
      type='button'
      onClick={onSelect}
      aria-checked={selected}
      className={cn(
        'flex w-full items-center gap-4 rounded-lg border bg-card px-5 py-4 text-left transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
        selected
          ? 'border-2 border-primary bg-primary-tint-soft'
          : 'border-input hover:border-primary'
      )}
    >
      <span
        className={cn(
          'grid size-5 shrink-0 place-items-center rounded-full border-2',
          selected ? 'border-primary' : 'border-input'
        )}
      >
        {selected && <span className='size-2.5 rounded-full bg-primary' />}
      </span>
      <span className={cn('flex flex-col', className)}>
        <span className='font-semibold'>{label}</span>
        {hint && <span className='text-sm text-muted-foreground'>{hint}</span>}
      </span>
    </button>
  );
}
