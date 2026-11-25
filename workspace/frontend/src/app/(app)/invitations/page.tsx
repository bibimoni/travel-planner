import type { Metadata } from 'next';

import { MyInvitations } from '@/modules/invitations/components/MyInvitations';

export const metadata: Metadata = { title: 'Lời mời tham gia' };

export default function Page() {
  return <MyInvitations />;
}
