import type { Metadata } from 'next';

import { TripsListPage } from '@/modules/trips/components/workspace/TripsListPage';

export const metadata: Metadata = { title: 'Chuyến đi' };

export default function Page() {
  return <TripsListPage />;
}
