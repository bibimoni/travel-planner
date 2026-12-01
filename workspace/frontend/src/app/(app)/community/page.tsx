import type { Metadata } from 'next';

import { CommunityPage } from '@/modules/community/components/CommunityPage';

export const metadata: Metadata = { title: 'Cộng đồng' };

export default function Page() {
  return <CommunityPage />;
}
