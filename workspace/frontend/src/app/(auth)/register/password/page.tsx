import { Suspense } from 'react';

import type { Metadata } from 'next';

import { RegisterPasswordForm } from '@/modules/auth/components/RegisterPasswordForm';

export const metadata: Metadata = { title: 'Đặt mật khẩu' };

export default function Page() {
  return (
    <Suspense>
      <RegisterPasswordForm />
    </Suspense>
  );
}
