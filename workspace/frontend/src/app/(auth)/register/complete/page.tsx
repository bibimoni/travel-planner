import { Suspense } from 'react';

import type { Metadata } from 'next';

import { CompleteRegistrationForm } from '@/modules/auth/components/CompleteRegistrationForm';

export const metadata: Metadata = { title: 'Đặt mật khẩu' };

export default function Page() {
  return (
    <Suspense>
      <CompleteRegistrationForm />
    </Suspense>
  );
}
