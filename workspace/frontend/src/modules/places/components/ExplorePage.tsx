'use client';

import dynamic from 'next/dynamic';
import { useSearchParams } from 'next/navigation';

import { isGinTripId } from '@/modules/trips/tripId';

import { GinExplorePage } from './GinExplorePage';

// Only demo trips need it, so nobody else downloads it.
const DemoExplorePage = dynamic(() => import('./DemoExplorePage'));

/**
 * Khám phá (UC-06-0002): browse and filter places. Opened from a trip
 * (`?trip=`), members also see fit and can choose a place (UC-06-0003).
 */
export function ExplorePage() {
  const tripId = useSearchParams().get('trip') ?? undefined;
  // Demo trips keep the illustrated catalogue; everything else is real data.
  return tripId && !isGinTripId(tripId) ? (
    <DemoExplorePage />
  ) : (
    <GinExplorePage tripId={tripId} />
  );
}
