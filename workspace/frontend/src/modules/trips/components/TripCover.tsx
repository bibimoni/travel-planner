import Image from 'next/image';
import { ImageIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

import { coverColour, destinationPhoto } from './coverFallback';

/**
 * Skip the optimizer for data:/blob: previews and for /storage/ uploads: Nginx
 * serves those, so the Next server cannot fetch them from itself.
 */
const isDirect = (src: string) => /^(data:|blob:|\/storage\/)/.test(src);

/**
 * A trip's cover photo. Without one, a trip given by `tripId` gets a photo of the
 * place in its name, or a colour of its own; otherwise a plain placeholder shows.
 * The parent sets the size and must be `relative`.
 */
export function TripCover({
  name,
  sizes,
  tripId,
  priority,
  className,
  src: uploaded,
}: {
  name: string;
  sizes: string;
  tripId?: string;
  src: null | string;
  priority?: boolean;
  className?: string;
}) {
  const src = uploaded ?? (tripId ? destinationPhoto(name, tripId) : null);
  if (!src) {
    return (
      <span
        aria-hidden
        style={tripId ? { background: coverColour(tripId) } : undefined}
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
      // Shows until the photo has loaded.
      style={tripId ? { background: coverColour(tripId) } : undefined}
    />
  );
}
