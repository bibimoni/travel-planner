import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ExplorePage } from '@/modules/places/components/ExplorePage';

export const metadata: Metadata = { title: 'Khám phá' };

/** Stays mounted for /explore and /explore/:placeId (sitemap "Chi tiết địa điểm"). */
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <Suspense>
      <ExplorePage />
      {children}
    </Suspense>
  );
}
