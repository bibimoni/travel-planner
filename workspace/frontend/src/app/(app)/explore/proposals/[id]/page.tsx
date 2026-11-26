import type { Metadata } from 'next';

import { ProposalPage } from '@/modules/community/components/CommunitySubPages';

export const metadata: Metadata = { title: 'Đề xuất địa điểm' };

export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <ProposalPage id={id} />;
}
