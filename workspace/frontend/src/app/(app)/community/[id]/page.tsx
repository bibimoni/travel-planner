import type { Metadata } from 'next';

import { ReferenceDetailPage } from '@/modules/community/components/ReferenceDetailPage';

export const metadata: Metadata = { title: 'Chuyến đi tham khảo' };

export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <ReferenceDetailPage id={id} />;
}
