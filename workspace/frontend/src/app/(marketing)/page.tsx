import type { Metadata } from 'next';

import { LandingPage } from '@/modules/marketing/components/LandingPage';

export const metadata: Metadata = {
  title: { absolute: 'HarmoTrek · Lịch trình nhóm, hợp ý mọi người' },
};

export default function Home() {
  return <LandingPage />;
}
