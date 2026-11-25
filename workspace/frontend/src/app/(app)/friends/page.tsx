import type { Metadata } from 'next';

import { FriendsPage } from '@/modules/friends/components/FriendsPage';

export const metadata: Metadata = { title: 'Bạn bè' };

export default function Page() {
  return <FriendsPage />;
}
