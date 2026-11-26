'use client';

import { useState, useEffect } from 'react';

import { toString, toDataURL } from 'qrcode';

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

/** PNG file of a QR code, for saving or sharing (UC-04-0002 step 3). */
export const qrPngFile = async (value: string, fileName: string) => {
  const url = await toDataURL(value, {
    margin: 2,
    width: 720,
    errorCorrectionLevel: 'M',
  });
  const blob = await (await fetch(url)).blob();
  return new File([blob], fileName, { type: 'image/png' });
};
