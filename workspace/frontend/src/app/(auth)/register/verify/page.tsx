import { Suspense } from 'react';

import type { Metadata } from 'next';

import { VerifyEmailForm } from '@/modules/auth/components/VerifyEmailForm';

export const metadata: Metadata = { title: 'Xác minh email' };

export default function Page() {
  return (
    <Suspense>
      <VerifyEmailForm />
    </Suspense>
  );
}
