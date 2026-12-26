'use client';

import dynamic from 'next/dynamic';

import { Skeleton } from '@/shared/components/ui/skeleton';

const load = () => import('@/shared/components/LeafletMap');

/** Leaflet touches `window` on import, so the map only loads in the browser. */
export const LazyLeafletMap = dynamic(load, {
  ssr: false,
  loading: () => <Skeleton className='size-full rounded-none' />,
});

/** Fetches the map's code ahead of the first map. */
export const preloadLeafletMap = () => {
  void load().catch(() => {});
};
