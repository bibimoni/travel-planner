import { Suspense } from 'react';

import type { Metadata } from 'next';

import { LivePage } from '@/modules/tracking/components/LivePage';

export const metadata: Metadata = { title: 'Theo dõi chuyến đi' };

/** Stays mounted for /live/report, /live/settings… so dialog state survives URL changes. */
export default async function Layout({
  params,
  children,
}: {
  children: React.ReactNode;
  params: Promise<{ tripId: string }>;
}) {
  const { tripId } = await params;
  return (
    <Suspense>
      <LivePage tripId={tripId} />
      {children}
    </Suspense>
  );
}
