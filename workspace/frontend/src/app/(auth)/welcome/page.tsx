import { Suspense } from 'react';

import type { Metadata } from 'next';

import { WelcomeCard } from '@/modules/auth/components/WelcomeCard';

export const metadata: Metadata = { title: 'Chào mừng' };

export default function Page() {
  return (
    <Suspense>
      <WelcomeCard />
    </Suspense>
  );
}
