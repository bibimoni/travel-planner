import { cn } from '@/shared/lib/utils';

/** A dot with an expanding ring, for "live" things (trip in progress, next task). */
export function LiveDot({ className = 'bg-kinetic' }: { className?: string }) {
  return (
    <span aria-hidden className='relative inline-flex size-2.5 shrink-0'>
      <span
        className={cn(
          'absolute inset-0 animate-live-ping rounded-full',
          className
        )}
      />
      <span className={cn('relative size-2.5 rounded-full', className)} />
    </span>
  );
}
