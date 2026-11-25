'use client';

import { useState, useEffect } from 'react';

import { toString } from 'qrcode';

import { cn } from '@/shared/lib/utils';
import { Skeleton } from '@/shared/components/ui/skeleton';

/** QR drawn locally as SVG. Dark modules use --ink; the quiet zone stays white. */
export function QrCode({
  value,
  label,
  className,
}: {
  value: string;
  label: string;
  className?: string;
}) {
  const [svg, setSvg] = useState<null | string>(null);

  useEffect(() => {
    let cancelled = false;
    toString(value, { margin: 1, type: 'svg', errorCorrectionLevel: 'M' }).then(
      result => {
        if (!cancelled) setSvg(result);
      }
    );
    return () => {
      cancelled = true;
    };
  }, [value]);

  if (!svg)
    return <Skeleton className={cn('aspect-square w-full', className)} />;

  return (
    <div
      role='img'
      aria-label={label}
      dangerouslySetInnerHTML={{ __html: svg }}
      className={cn(
        'aspect-square w-full rounded-md bg-white p-1 [&_svg]:size-full',
        className
      )}
    />
  );
}
