import type { Metadata } from 'next';

import { ProposalsPage } from '@/modules/community/components/CommunitySubPages';

export const metadata: Metadata = { title: 'Đề xuất của bạn' };

export default function Page() {
  return <ProposalsPage />;
}
