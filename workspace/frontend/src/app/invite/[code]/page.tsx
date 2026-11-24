import type { Metadata } from 'next';

import { InviteLinkCard } from '@/modules/invitations/components/InviteLinkCard';

export const metadata: Metadata = { title: 'Lời mời tham gia chuyến đi' };

export default async function InvitePage({
  params,
}: {
  params: Promise<{ code: string }>;
}) {
  const { code } = await params;
  return <InviteLinkCard code={code} />;
}
