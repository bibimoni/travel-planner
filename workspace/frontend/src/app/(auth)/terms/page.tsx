import { Suspense } from 'react';

import type { Metadata } from 'next';

import { TermsConsent } from '@/modules/auth/components/TermsConsent';

export const metadata: Metadata = { title: 'Điều khoản đã cập nhật' };

export default function Page() {
  return (
    <Suspense>
      <TermsConsent />
    </Suspense>
  );
}
