import * as React from 'react';

import { cn } from '@/shared/lib/utils';

function Input({ type, className, ...props }: React.ComponentProps<'input'>) {
  return (
    <input
      type={type}
      data-slot='input'
      className={cn(
        'h-12 w-full min-w-0 rounded-md border border-input bg-card px-3.5 text-[15px] transition-colors outline-none placeholder:text-subtle-foreground disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-secondary disabled:opacity-60',
        'file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium',
        'focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand',
        'aria-invalid:border-destructive aria-invalid:ring-1 aria-invalid:ring-destructive',
        className
      )}
      {...props}
    />
  );
}

export { Input };
