'use client';

import type { TravelPreferences } from '@/modules/preferences/types';
import type { PreferenceQuestion } from '@/modules/preferences/constants';

import { cn } from '@/shared/lib/utils';
import { ChoiceChip, ChoiceCard } from '@/shared/components/ChoiceChip';

import { ImageChoiceTile } from './ImageChoiceTile';

type QuestionFieldProps = {
  value: TravelPreferences;
  question: PreferenceQuestion;
  /** `onboarding`: big photo tiles, radio cards. `compact`: profile page. */
  density?: 'compact' | 'onboarding';
  onChange: (next: TravelPreferences) => void;
};

/**
 * Renders one preference question from PREFERENCE_QUESTIONS by its kind:
 * photo tiles (+ optional chips) for multi-choice with photos, chips for
 * plain multi-choice, radio cards for single choice.
 */
export function QuestionField({
  value,
  question,
  onChange,
  density = 'onboarding',
}: QuestionFieldProps) {
  const key = question.key;

  if (question.kind === 'single') {
    const current = value[key] as null | string;
    return (
      <div
        role='radiogroup'
        aria-label={question.title}
        className={cn(
          // Columns follow the space the form really has (container query),
          // so a side menu + summary never squeeze three columns.
          density === 'compact'
            ? 'grid gap-2 @lg:grid-cols-3'
            : 'grid max-w-xl gap-3'
        )}
      >
        {question.options.map(o => (
          <ChoiceCard
            key={o.value}
            hint={o.hint}
            label={o.label}
            selected={current === o.value}
            onSelect={() =>
              onChange({
                ...value,
                [key]: current === o.value ? null : o.value,
              })
            }
          />
        ))}
      </div>
    );
  }

  const selected = value[key] as string[];
  const toggle = (v: string) =>
    onChange({
      ...value,
      [key]: selected.includes(v)
        ? selected.filter(s => s !== v)
        : [...selected, v],
    });

  const withImages = question.options.every(o => o.image);
  const chips = question.chips;

  return (
    <div className='space-y-5'>
      {withImages ? (
        <div
          className={cn(
            'grid gap-3',
            density === 'compact'
              ? 'grid-cols-2 @lg:grid-cols-3'
              : 'grid-cols-2 md:grid-cols-3'
          )}
        >
          {question.options.map(o => (
            <ImageChoiceTile
              key={o.value}
              label={o.label}
              image={o.image!}
              onToggle={() => toggle(o.value)}
              selected={selected.includes(o.value)}
              variant={density === 'compact' ? 'card' : 'photo'}
            />
          ))}
        </div>
      ) : (
        <ChipGroup
          onToggle={toggle}
          selected={selected}
          options={question.options}
        />
      )}
      {chips && (
        <div className='space-y-2.5'>
          {density === 'onboarding' && (
            <p className='text-sm font-semibold text-muted-foreground'>
              {chips.title}
            </p>
          )}
          <ChipGroup
            onToggle={toggle}
            selected={selected}
            options={chips.options}
          />
        </div>
      )}
    </div>
  );
}

function ChipGroup({
  options,
  selected,
  onToggle,
}: {
  selected: string[];
  onToggle: (v: string) => void;
  options: { label: string; value: string }[];
}) {
  return (
    <div className='flex flex-wrap gap-2'>
      {options.map(o => (
        <ChoiceChip
          key={o.value}
          onToggle={() => onToggle(o.value)}
          selected={selected.includes(o.value)}
        >
          {o.label}
        </ChoiceChip>
      ))}
    </div>
  );
}
