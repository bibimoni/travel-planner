'use client';

import { useState } from 'react';

import { EyeIcon, EyeOffIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Input } from '@/shared/components/ui/input';

export function PasswordInput({
  className,
  ...props
}: React.ComponentProps<'input'>) {
  const [visible, setVisible] = useState(false);
  return (
    <div className='relative'>
      <Input
        {...props}
        className={cn('pr-12', className)}
        type={visible ? 'text' : 'password'}
      />
      <button
        type='button'
        onClick={() => setVisible(v => !v)}
        aria-label={visible ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'}
        className='absolute top-1/2 right-1.5 grid size-9 -translate-y-1/2 place-items-center rounded-md text-muted-foreground hover:bg-secondary'
      >
        {visible ? (
          <EyeOffIcon className='size-[18px]' />
        ) : (
          <EyeIcon className='size-[18px]' />
        )}
      </button>
    </div>
  );
}
