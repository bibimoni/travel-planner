import Image from 'next/image';

import { cn } from '@/shared/lib/utils';

/** Google "G" logo (public/images/google.png). Decorative: the label says "Google". */
export function GoogleIcon({
  size = 20,
  className,
}: {
  size?: number;
  className?: string;
}) {
  return (
    <Image
      alt=''
      aria-hidden
      width={size}
      height={size}
      src='/images/google.png'
      className={cn('shrink-0', className)}
    />
  );
}
