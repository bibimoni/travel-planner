import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ResetLinkSent } from '@/modules/auth/components/ResetLinkSent';

export const metadata: Metadata = { title: 'Kiểm tra hộp thư' };

export default function Page() {
  return (
    <Suspense>
      <ResetLinkSent />
    </Suspense>
  );
}
