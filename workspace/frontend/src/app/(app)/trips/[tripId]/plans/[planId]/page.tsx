import type { Metadata } from 'next';

import { PlanDetailPage } from '@/modules/plans/components/PlanDetailPage';

export const metadata: Metadata = { title: 'Chi tiết phương án' };

export default async function Page({
  params,
}: {
  params: Promise<{ tripId: string; planId: string }>;
}) {
  const { tripId, planId } = await params;
  return <PlanDetailPage tripId={tripId} planId={planId} />;
}
