import Link from 'next/link';

import { cn } from '@/shared/lib/utils';
import { Logo } from '@/shared/components/Logo';

type OnboardingShellProps = {
  /** 1–6 while answering; 7 on review/done (all filled). */
  step: number;
  total: number;
  /** Top-right "Bỏ qua" (skip this question). */
  skipHref?: string;
  /** Sticky bottom bar (Quay lại / Tiếp tục). */
  footer?: React.ReactNode;
  children: React.ReactNode;
};

/** Frame of the first-time preference questions (frames onb-*). */
export function OnboardingShell({
  step,
  total,
  footer,
  skipHref,
  children,
}: OnboardingShellProps) {
  return (
    <div className='flex min-h-dvh flex-col bg-background'>
      <header className='mx-auto flex w-full max-w-3xl items-center gap-4 px-4 py-4 md:px-6'>
        <Logo size='sm' href='/home' />
        <div
          aria-valuemin={0}
          role='progressbar'
          aria-label='Tiến độ'
          aria-valuemax={total}
          className='flex flex-1 gap-1.5'
          aria-valuenow={Math.min(step - 1, total)}
        >
          {Array.from({ length: total }, (_, i) => (
            <span
              key={i}
              className='h-1 flex-1 overflow-hidden rounded-full bg-border'
            >
              <span
                className={cn(
                  'block h-full rounded-full bg-primary transition-[width] duration-500',
                  i < step - 1 ? 'w-full' : i === step - 1 ? 'w-1/2' : 'w-0'
                )}
              />
            </span>
          ))}
        </div>
        {skipHref && (
          <Link
            href={skipHref}
            className='text-sm font-semibold text-muted-foreground hover:text-foreground'
          >
            Bỏ qua
          </Link>
        )}
      </header>
      <main className='mx-auto w-full max-w-3xl flex-1 px-4 pt-6 pb-32 md:px-6'>
        {children}
      </main>
      {footer && (
        <footer className='fixed inset-x-0 bottom-0 z-20 border-t bg-card/95 py-3 backdrop-blur-sm'>
          <div className='mx-auto flex max-w-3xl items-center justify-between gap-3 px-4 md:px-6'>
            {footer}
          </div>
        </footer>
      )}
    </div>
  );
}
