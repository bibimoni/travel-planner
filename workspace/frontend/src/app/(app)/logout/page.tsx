import type { Metadata } from 'next';

import { LogoutPage } from '@/modules/auth/components/LogoutPage';

export const metadata: Metadata = { title: 'Đăng xuất' };

export default function Page() {
  return <LogoutPage />;
}
