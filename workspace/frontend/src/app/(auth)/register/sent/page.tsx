import { Suspense } from 'react';

import type { Metadata } from 'next';

import { RegisterCodeForm } from '@/modules/auth/components/RegisterCodeForm';

export const metadata: Metadata = { title: 'Nhập mã xác minh' };

export default function Page() {
  return (
    <Suspense>
      <RegisterCodeForm />
    </Suspense>
  );
}
