import { Suspense } from 'react';

import type { Metadata } from 'next';

import { TripWorkspace } from '@/modules/trips/components/workspace/TripWorkspace';

export const metadata: Metadata = { title: 'Chuyến đi' };

export default async function Page({
  params,
}: {
  params: Promise<{ tripId: string }>;
}) {
  const { tripId } = await params;
  return (
    <Suspense>
      <TripWorkspace tripId={tripId} />
    </Suspense>
  );
}
