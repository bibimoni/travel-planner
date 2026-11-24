import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ForgotPasswordForm } from '@/modules/auth/components/ForgotPasswordForm';

export const metadata: Metadata = { title: 'Quên mật khẩu' };

export default function Page() {
  return (
    <Suspense>
      <ForgotPasswordForm />
    </Suspense>
  );
}
