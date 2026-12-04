import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ResetCodeForm } from '@/modules/auth/components/ResetCodeForm';

export const metadata: Metadata = { title: 'Nhập mã xác minh' };

export default function Page() {
  return (
    <Suspense>
      <ResetCodeForm />
    </Suspense>
  );
}
