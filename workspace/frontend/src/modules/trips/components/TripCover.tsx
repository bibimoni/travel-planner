import Image from 'next/image';
import { ImageIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

/** Uploaded files can come back as data: or blob: URLs (mock / preview); skip the optimizer for those. */
const isInline = (src: string) => /^(data|blob):/.test(src);

/**
 * A trip's cover photo, or a plain placeholder when the trip has none.
 * The parent sets the size and must be `relative`.
 */
export function TripCover({
  src,
  name,
  sizes,
  priority,
  className,
}: {
  name: string;
  sizes: string;
  src: null | string;
  priority?: boolean;
  className?: string;
}) {
  if (!src) {
    return (
      <span
        aria-hidden
        className={cn(
          'absolute inset-0 grid place-items-center bg-[linear-gradient(135deg,#0B72B9,#0E3A5C)] font-bold text-white/90 select-none',
          className
        )}
      >
        {name.trim().charAt(0).toUpperCase() || <ImageIcon />}
      </span>
    );
  }
  return (
    <Image
      fill
      alt=''
      src={src}
      sizes={sizes}
      priority={priority}
      unoptimized={isInline(src)}
      className={cn('object-cover', className)}
    />
  );
}
