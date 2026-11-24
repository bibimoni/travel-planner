'use client';

import { useState, useEffect } from 'react';

import { usePathname } from 'next/navigation';

import {
  type HeaderVariant,
  GLASS_SECTION_SELECTOR,
} from '@/shared/constants/header';

export type { HeaderVariant };

/**
 * 'glass' while any pixel of the `[data-header-variant="glass"]` block is in
 * the viewport, 'default' after it scrolls out.
 *
 * `initial` is what the header renders before the observer reports (SSR and
 * the first frame). Pass 'glass' on pages that start with a glass hero so the
 * header does not flash white; pages without that block keep 'default'.
 */
export function useHeaderVariant(
  initial: HeaderVariant = 'default'
): HeaderVariant {
  const pathname = usePathname();
  const [variant, setVariant] = useState<HeaderVariant>(initial);

  useEffect(() => {
    const target = document.querySelector(GLASS_SECTION_SELECTOR);
    if (!target) return;
    const observer = new IntersectionObserver(
      ([entry]) => setVariant(entry?.isIntersecting ? 'glass' : 'default'),
      { threshold: 0 }
    );
    observer.observe(target);
    return () => {
      observer.disconnect();
      setVariant('default');
    };
  }, [pathname]);

  return variant;
}
