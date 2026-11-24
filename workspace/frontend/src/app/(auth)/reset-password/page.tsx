import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ResetPasswordForm } from '@/modules/auth/components/ResetPasswordForm';

export const metadata: Metadata = { title: 'Đặt mật khẩu mới' };

export default function Page() {
  return (
    <Suspense>
      <ResetPasswordForm />
    </Suspense>
  );
}
