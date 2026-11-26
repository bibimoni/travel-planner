import { Suspense } from 'react';

import type { Metadata } from 'next';

import { NewTripPage } from '@/modules/trips/components/NewTripPage';

export const metadata: Metadata = { title: 'Tạo chuyến đi' };

export default function Page() {
  return (
    <Suspense>
      <NewTripPage />
    </Suspense>
  );
}
