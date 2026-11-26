import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ExplorePage } from '@/modules/places/components/ExplorePage';

export const metadata: Metadata = { title: 'Khám phá' };

export default function Page() {
  return (
    <Suspense>
      <ExplorePage />
    </Suspense>
  );
}
