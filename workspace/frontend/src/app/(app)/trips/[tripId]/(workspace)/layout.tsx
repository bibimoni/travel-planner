import { Suspense } from 'react';

import type { Metadata } from 'next';

import { TripWorkspace } from '@/modules/trips/components/workspace/TripWorkspace';

export const metadata: Metadata = { title: 'Chuyến đi' };

/**
 * One trip screen for all its sub-routes (sitemap "Màn hình chuyến đi"): the
 * workspace stays mounted while tabs and dialogs change with the URL. The
 * pages below render nothing; TripWorkspace reads the path.
 */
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
      <TripWorkspace key={tripId} tripId={tripId} />
      {children}
    </Suspense>
  );
}
