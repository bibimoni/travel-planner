import type { Metadata } from 'next';

import { PreferencesEditor } from '@/modules/profile/components/PreferencesEditor';

export const metadata: Metadata = { title: 'Sở thích du lịch' };

export default function Page() {
  return <PreferencesEditor />;
}
