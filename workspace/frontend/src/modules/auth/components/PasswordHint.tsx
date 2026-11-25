'use client';

import { useState } from 'react';

import { CheckIcon, CircleIcon, CircleAlertIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { PASSWORD_RULES } from '@/modules/auth/validators/authSchemas';
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from '@/shared/components/ui/hover-card';

/**
 * The (!) next to a new-password label. Shows the password rules on hover or
 * keyboard focus (tap on touch screens); each rule ticks off live as the user
 * types, so they can see why the password is weak or strong.
 */
export function PasswordHint({ value = '' }: { value?: string }) {
  const required = PASSWORD_RULES.filter(r => r.required);
  const extra = PASSWORD_RULES.filter(r => !r.required);
  // Controlled so a tap can open it on touch screens, which have no hover.
  const [open, setOpen] = useState(false);

  return (
    <HoverCard
      open={open}
      openDelay={120}
      closeDelay={150}
      onOpenChange={setOpen}
    >
      <HoverCardTrigger asChild>
        <button
          type='button'
          aria-label='Cách đặt mật khẩu mạnh'
          onClick={e => {
            e.preventDefault();
            setOpen(o => !o);
          }}
          className='grid size-5 place-items-center rounded-full text-subtle-foreground transition-colors outline-none hover:text-primary focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:text-primary'
        >
          <CircleAlertIcon className='size-4' />
        </button>
      </HoverCardTrigger>
      <HoverCardContent side='top' align='start' className='w-80 p-4 text-sm'>
        <p className='font-semibold'>Cách đặt mật khẩu mạnh</p>
        <RuleGroup value={value} title='Bắt buộc' rules={required} />
        <RuleGroup rules={extra} value={value} title='Để mật khẩu mạnh hơn' />

        <div className='mt-3 rounded-md bg-secondary p-2.5 text-[13px]'>
          <p className='mt-1.5 text-muted-foreground'>
            Tránh tên, ngày sinh, số điện thoại và mật khẩu bạn đã dùng ở nơi
            khác.
          </p>
        </div>
      </HoverCardContent>
    </HoverCard>
  );
}

function RuleGroup({
  title,
  rules,
  value,
}: {
  title: string;
  value: string;
  rules: typeof PASSWORD_RULES;
}) {
  return (
    <div className='mt-3'>
      <p className='mb-1.5 text-[11px] font-bold tracking-[0.05em] text-subtle-foreground uppercase'>
        {title}
      </p>
      <ul className='space-y-1'>
        {rules.map(rule => {
          const passed = rule.test(value);
          return (
            <li
              key={rule.id}
              className={cn(
                'flex items-center gap-2 transition-colors',
                passed ? 'text-[#15803D]' : 'text-muted-foreground'
              )}
            >
              {passed ? (
                <CheckIcon className='size-3.5 shrink-0' />
              ) : (
                <CircleIcon className='size-3.5 shrink-0 opacity-50' />
              )}
              {rule.label}
              <span className='sr-only'>
                {passed ? ' (đã đạt)' : ' (chưa đạt)'}
              </span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
