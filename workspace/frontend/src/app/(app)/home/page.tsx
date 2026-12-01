import { Suspense } from 'react';

import type { Metadata } from 'next';

import { HomePage } from '@/modules/home/components/HomePage';

export const metadata: Metadata = { title: 'Trang của tôi' };

export default function Page() {
  return (
    <Suspense>
      <HomePage />
    </Suspense>
  );
}
