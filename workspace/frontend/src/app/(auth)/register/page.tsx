import { Suspense } from 'react';

import type { Metadata } from 'next';

import { RegisterForm } from '@/modules/auth/components/RegisterForm';

export const metadata: Metadata = { title: 'Đăng ký' };

export default function Page() {
  return (
    <Suspense>
      <RegisterForm />
    </Suspense>
  );
}
