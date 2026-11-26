import { Suspense } from 'react';

import type { Metadata } from 'next';

import { ComparePage } from '@/modules/plans/components/ComparePage';

export const metadata: Metadata = { title: 'So sánh phương án' };

export default async function Page({
  params,
}: {
  params: Promise<{ tripId: string; planId: string }>;
}) {
  const { tripId, planId } = await params;
  return (
    <Suspense>
      <ComparePage planA={planId} tripId={tripId} />
    </Suspense>
  );
}
