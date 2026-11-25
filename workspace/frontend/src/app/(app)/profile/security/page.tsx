import type { Metadata } from 'next';

import { SecuritySettings } from '@/modules/profile/components/SecuritySettings';

export const metadata: Metadata = { title: 'Đăng nhập và bảo mật' };

export default function Page() {
  return <SecuritySettings />;
}
