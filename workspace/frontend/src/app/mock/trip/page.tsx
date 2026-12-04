import type { Metadata } from 'next';

import { AssistantMockPage } from '@/modules/assistant-mock/components/AssistantMockPage';

export const metadata: Metadata = { title: 'Mock trợ lý chuyến đi' };

export default async function MockTripPage({
  searchParams,
}: {
  searchParams: Promise<{ tripId?: string }>;
}) {
  const { tripId = '' } = await searchParams;
  return <AssistantMockPage initialTripId={tripId} />;
}
