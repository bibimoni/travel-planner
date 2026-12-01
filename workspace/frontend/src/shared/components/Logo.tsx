import Link from 'next/link';
import Image from 'next/image';

import { cn } from '@/shared/lib/utils';

type LogoProps = {
  href?: string;
  className?: string;
  /** White wordmark for photo / dark backgrounds. */
  inverted?: boolean;
  size?: 'sm' | 'md';
};

export function Logo({
  className,
  href = '/',
  size = 'md',
  inverted = false,
}: LogoProps) {
  const icon = size === 'sm' ? 'h-7 w-6' : 'h-[34px] w-[29px]';
  return (
    <Link
      href={href}
      aria-label='HarmoTrek, trang chủ'
      className={cn('inline-flex items-center gap-2', className)}
    >
      <span className={cn('relative shrink-0', icon)}>
        <Image
          fill
          alt=''
          sizes='32px'
          src='/images/logo.png'
          className='object-contain'
        />
      </span>
      <span
        className={cn(
          'font-bold tracking-[-0.02em]',
          size === 'sm' ? 'text-lg' : 'text-[19px]',
          inverted
            ? 'text-white'
            : 'text-foreground transition-colors [.header-glass_&]:text-white'
        )}
      >
        HarmoTrek
      </span>
    </Link>
  );
}
