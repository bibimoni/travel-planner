'use client';

import type { SystemRequest, AskUserQuestion } from '../types';

import { useRef, useState } from 'react';

import { Input } from '@/shared/components/ui/input';
import { Label } from '@/shared/components/ui/label';
import { Button } from '@/shared/components/ui/button';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { RadioGroup, RadioGroupItem } from '@/shared/components/ui/radio-group';

type Value = number | string | boolean | string[];

export function AskUserForm({
  request,
  disabled,
  onSubmit,
}: {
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
      questions.map(question => [
        question.id,
        question.type === 'confirm'
          ? false
          : question.type === 'multi_choice'
            ? []
            : '',
      ])
    )
  );
  const touched = useRef(new Set<string>());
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
          question.type === 'integer' || question.type === 'vnd'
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
            step={type === 'number' ? 1 : undefined}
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

  return (
    <form
      aria-label='Câu hỏi của trợ lý'
      className='mt-4 space-y-4 rounded-lg border border-primary/30 bg-primary/5 p-4'
      onSubmit={event => {
        event.preventDefault();
        const answers = Object.fromEntries(
          questions.flatMap(question => {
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
      {questions.map((question, index) => {
        const id = `ask-${call.toolCallId}-${index}`;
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
      <Button type='submit' disabled={disabled}>
        Gửi câu trả lời
      </Button>
    </form>
  );
}
