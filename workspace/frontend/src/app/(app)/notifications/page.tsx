import type { Metadata } from 'next';

import { NotificationsPage } from '@/modules/notifications/components/NotificationsPage';

export const metadata: Metadata = { title: 'Thông báo' };

export default function Page() {
  return <NotificationsPage />;
}
