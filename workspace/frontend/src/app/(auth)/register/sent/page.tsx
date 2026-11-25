import { Suspense } from 'react';

import type { Metadata } from 'next';

import { RegisterLinkSent } from '@/modules/auth/components/RegisterLinkSent';

export const metadata: Metadata = { title: 'Kiểm tra hộp thư' };

export default function Page() {
  return (
    <Suspense>
      <RegisterLinkSent />
    </Suspense>
  );
}
