import { Loader2Icon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

export function PageLoader({ className }: { className?: string }) {
  return (
    <div className={cn('grid min-h-[40vh] place-items-center', className)}>
      <Loader2Icon
        aria-label='Đang tải'
        className='size-6 animate-spin text-primary'
      />
    </div>
  );
}
