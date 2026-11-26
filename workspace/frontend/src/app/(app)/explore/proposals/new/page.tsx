import type { Metadata } from 'next';

import { NewProposalPage } from '@/modules/community/components/CommunitySubPages';

export const metadata: Metadata = { title: 'Đề xuất địa điểm mới' };

export default function Page() {
  return <NewProposalPage />;
}
