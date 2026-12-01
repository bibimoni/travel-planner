import { Suspense } from 'react';

import type { Metadata } from 'next';

import { PublishPage } from '@/modules/community/components/CommunitySubPages';

export const metadata: Metadata = { title: 'Đăng chuyến đi tham khảo' };

export default function Page() {
  return (
    <Suspense>
      <PublishPage />
    </Suspense>
  );
}
