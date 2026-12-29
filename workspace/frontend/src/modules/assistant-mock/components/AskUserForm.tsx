'use client';

import type { AskUserValue, SystemRequest, AskUserQuestion } from '../types';

import { useRef, useState } from 'react';

import { Input } from '@/shared/components/ui/input';
import { Label } from '@/shared/components/ui/label';
import { Button } from '@/shared/components/ui/button';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { RadioGroup, RadioGroupItem } from '@/shared/components/ui/radio-group';

type Value = AskUserValue;

const initialValue = (question: AskUserQuestion): Value => {
  const value = question.value;
  if (question.type === 'multi_choice') {
    return Array.isArray(value) ? value : [];
  }
  if (question.type === 'confirm') {
    return typeof value === 'boolean' ? value : false;
  }
  if (
    (question.type === 'integer' ||
      question.type === 'vnd' ||
      question.type === 'number') &&
    typeof value === 'number'
  ) {
    return value;
  }
  return value === null || value === undefined ? '' : String(value);
};

export function AskUserForm({
  request,
  compact,
  disabled,
  onSubmit,
}: {
  /** Fold the parameters away: the caller has already shown them. */
  compact?: boolean;
  disabled: boolean;
  request: SystemRequest;
  onSubmit: (toolCallId: string, answers: Record<string, Value>) => void;
}) {
  const call = request.toolCalls?.find(
    item =>
      item.toolCallId === request.result?.pendingQuestion &&
      item.toolName === 'ask_user'
  );
  const questions = call?.args.questions ?? [];
  const [values, setValues] = useState<Record<string, Value>>(() =>
    Object.fromEntries(
      questions.map(question => [question.id, initialValue(question)])
    )
  );
  const touched = useRef(new Set<string>());
  const [expanded, setExpanded] = useState(false);
  if (!call || questions.length === 0) return null;

  const change = (id: string, value: Value) => {
    touched.current.add(id);
    setValues(current => ({ ...current, [id]: value }));
  };

  const control = (question: AskUserQuestion, index: number) => {
    const id = `ask-${call.toolCallId}-${index}`;
    const value = values[question.id] ?? '';
    switch (question.type) {
      case 'choice':
        return (
          <RadioGroup
            id={id}
            disabled={disabled}
            value={String(value)}
            aria-label={question.prompt}
            onValueChange={choice => change(question.id, choice)}
          >
            {(question.options ?? []).map(option => (
              <div key={option.value} className='flex items-center gap-2'>
                <RadioGroupItem
                  value={option.value}
                  id={`${id}-${option.value}`}
                />
                <Label htmlFor={`${id}-${option.value}`}>{option.label}</Label>
              </div>
            ))}
          </RadioGroup>
        );
      case 'multi_choice':
        return (
          <div className='space-y-2'>
            {(question.options ?? []).map(option => (
              <div key={option.value} className='flex items-center gap-2'>
                <Checkbox
                  disabled={disabled}
                  id={`${id}-${option.value}`}
                  checked={Array.isArray(value) && value.includes(option.value)}
                  onCheckedChange={checked => {
                    const selected = Array.isArray(value) ? value : [];
                    change(
                      question.id,
                      checked
                        ? [...selected, option.value]
                        : selected.filter(item => item !== option.value)
                    );
                  }}
                />
                <Label htmlFor={`${id}-${option.value}`}>{option.label}</Label>
              </div>
            ))}
          </div>
        );
      case 'confirm':
        return (
          <Checkbox
            id={id}
            disabled={disabled}
            checked={value === true}
            onCheckedChange={checked => change(question.id, checked === true)}
          />
        );
      default: {
        const type =
          question.type === 'integer' ||
          question.type === 'vnd' ||
          question.type === 'number'
            ? 'number'
            : question.type === 'date' || question.type === 'time'
              ? question.type
              : 'text';
        return (
          <Input
            id={id}
            type={type}
            max={question.max}
            min={question.min}
            disabled={disabled}
            value={String(value)}
            required={question.required}
            step={
              type === 'number'
                ? question.type === 'number'
                  ? 'any'
                  : 1
                : undefined
            }
            onChange={event =>
              change(
                question.id,
                type === 'number'
                  ? Number.isNaN(event.target.valueAsNumber)
                    ? ''
                    : event.target.valueAsNumber
                  : event.target.value
              )
            }
          />
        );
      }
    }
  };

  const fields = (
    <>
      {(call.args.places?.length ?? 0) > 0 && (
        <section aria-label='Địa điểm trong tham số'>
          <h3 className='text-sm font-semibold'>Địa điểm trong tham số</h3>
          <ul className='mt-2 space-y-2'>
            {call.args.places?.map(place => (
              <li key={place.placeId} className='text-sm'>
                <span className='font-medium'>{place.name}</span>
                <span className='ml-2 inline-flex gap-1'>
                  {place.required && (
                    <span className='rounded-full bg-secondary px-2 py-0.5 text-xs'>
                      Bắt buộc
                    </span>
                  )}
                  {place.preferred && (
                    <span className='rounded-full bg-primary/10 px-2 py-0.5 text-xs text-primary'>
                      Ưu tiên
                    </span>
                  )}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {questions.map((question, index) => {
        const id = `ask-${call.toolCallId}-${index}`;
        if (question.readOnly) {
          return (
            <div key={question.id} className='space-y-1 text-sm'>
              <p className='font-medium'>{question.prompt}</p>
              {question.value !== null && question.value !== undefined && (
                <p className='text-muted-foreground'>
                  {String(question.value)}
                </p>
              )}
            </div>
          );
        }
        const labelled = !['choice', 'multi_choice'].includes(question.type);
        return (
          <fieldset
            key={question.id}
            className='space-y-2'
            aria-label={labelled ? undefined : question.prompt}
          >
            {labelled ? (
              <div className='flex items-center gap-2'>
                <Label htmlFor={id}>{question.prompt}</Label>
              </div>
            ) : (
              <legend className='text-sm font-medium'>{question.prompt}</legend>
            )}
            {control(question, index)}
          </fieldset>
        );
      })}
    </>
  );
  // A missing required value still has to be asked for in the open.
  const folded =
    compact &&
    call.args.kind === 'plan_parameters' &&
    questions.every(q => q.readOnly || !q.required || initialValue(q) !== '');

  return (
    <form
      aria-label='Câu hỏi của trợ lý'
      onInvalidCapture={() => setExpanded(true)}
      className='mt-4 space-y-4 rounded-lg border border-primary/30 bg-primary/5 p-4'
      onSubmit={event => {
        event.preventDefault();
        const answers = Object.fromEntries(
          questions.flatMap(question => {
            if (question.readOnly) return [];
            const value = values[question.id];
            if (
              !question.required &&
              !touched.current.has(question.id) &&
              (question.type === 'confirm' || question.type === 'multi_choice')
            ) {
              return [];
            }
            if (!question.required && value === '') return [];
            return [[question.id, value]];
          })
        );
        onSubmit(call.toolCallId, answers);
      }}
    >
      {call.args.reason && (
        <p className='text-sm font-medium'>{call.args.reason}</p>
      )}
      {(
        [
          ['Lưu ý trước khi gợi ý', call.args.warnings],
          ['Ghi chú chưa được áp dụng', call.args.unapplied],
          ['Xung đột cần xử lý', call.args.conflicts],
        ] as const
      ).map(([title, messages]) =>
        messages?.length ? (
          <section key={title} aria-label={title}>
            <h3 className='text-sm font-semibold text-amber-950'>{title}</h3>
            <ul className='mt-1 space-y-1 text-sm text-amber-950'>
              {messages.map((message, index) => (
                <li key={`${message.text}-${index}`}>
                  {message.text}
                  {message.quote && !message.text.includes(message.quote)
                    ? ` Trích: “${message.quote}”`
                    : ''}
                </li>
              ))}
            </ul>
          </section>
        ) : null
      )}
      {folded ? (
        <details
          open={expanded}
          onToggle={event => setExpanded(event.currentTarget.open)}
        >
          <summary className='cursor-pointer text-sm font-semibold'>
            Chỉnh tham số
          </summary>
          <div className='mt-3 space-y-4'>{fields}</div>
        </details>
      ) : (
        fields
      )}
      <Button type='submit' disabled={disabled}>
        {folded
          ? 'Tiếp tục gợi ý'
          : call.args.kind === 'plan_parameters'
            ? 'Xác nhận tham số'
            : 'Gửi câu trả lời'}
      </Button>
    </form>
  );
}
