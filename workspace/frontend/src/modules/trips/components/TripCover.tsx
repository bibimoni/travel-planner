import Image from 'next/image';
import { ImageIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

/**
 * Skip the optimizer for data:/blob: previews and for /storage/ uploads: Nginx
 * serves those, so the Next server cannot fetch them from itself.
 */
const isDirect = (src: string) => /^(data:|blob:|\/storage\/)/.test(src);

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
      unoptimized={isDirect(src)}
      className={cn('object-cover', className)}
    />
  );
}
