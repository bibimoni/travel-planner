import type { Metadata } from 'next';

import { ProfileInfoForm } from '@/modules/profile/components/ProfileInfoForm';

export const metadata: Metadata = { title: 'Thông tin cá nhân' };

export default function Page() {
  return <ProfileInfoForm />;
}
