import type { Metadata } from 'next';

import { FriendsPage } from '@/modules/friends/components/FriendsPage';

export const metadata: Metadata = { title: 'Lời mời kết bạn' };

/** Where a "friend request" notification points (`Link` set by Gin). */
export default function Page() {
  return <FriendsPage initialTab='received' />;
}
