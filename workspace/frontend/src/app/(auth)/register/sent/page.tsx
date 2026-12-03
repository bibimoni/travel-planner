import { Suspense } from 'react';

import type { Metadata } from 'next';

import { RegisterVerifyForm } from '@/modules/auth/components/RegisterVerifyForm';

export const metadata: Metadata = { title: 'Nhập mã xác minh' };

export default function Page() {
  return (
    <Suspense>
      <RegisterVerifyForm />
    </Suspense>
  );
}
