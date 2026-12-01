import { Suspense } from 'react';

import type { Metadata } from 'next';

import { LoginForm } from '@/modules/auth/components/LoginForm';

export const metadata: Metadata = { title: 'Đăng nhập' };

export default function Page() {
  return (
    <Suspense>
      <LoginForm />
    </Suspense>
  );
}
