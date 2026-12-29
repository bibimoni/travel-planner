'use client';

import type { ReferenceTripCard } from '@/modules/community/types';

import { useState, useEffect } from 'react';

import Image from 'next/image';
import { toast } from 'sonner';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { PageLoader } from '@/shared/components/PageLoader';
import { givenName, todayLabel } from '@/shared/lib/format';
import { useTrips } from '@/modules/trips/services/trips.query';
import { useHomeFeed } from '@/modules/home/services/home.query';
import { useUseReference } from '@/modules/community/services/community.query';
import { useMyInvitations } from '@/modules/invitations/services/invitations.query';
import {
  useCurrentUser,
  useCompleteTour,
} from '@/modules/auth/services/auth.query';

import { HomeTour } from './HomeTour';
import { homeFocus } from '../homeFeed';
import { QuickCreate } from './QuickCreate';
import { HomeDashboard } from './HomeDashboard';
import { GettingStarted } from './GettingStarted';
import { ReferenceTrips } from './ReferenceTrips';

/** /home: first-time layout for accounts with no trips, dashboard otherwise. */
export function HomePage() {
  const router = useRouter();
  // UC-09-0005: new trip with the reference itinerary kept as Phương án A.
  const fromReference = useUseReference();
  const params = useSearchParams();
  const user = useCurrentUser();
  const feed = useHomeFeed();
  const allTrips = useTrips({});
  const completeTour = useCompleteTour();
  const invitations = useMyInvitations();

  const [tourOpen, setTourOpen] = useState(
    !user.tourCompleted || params.get('tour') === '1'
  );

  // `?create=1` (older links) now lives at /trips/new; clean `?tour=` once consumed.
  useEffect(() => {
    if (params.get('create')) router.replace(ROUTES.TRIPS.NEW);
    else if (params.get('tour'))
      router.replace(ROUTES.DASHBOARD, { scroll: false });
  }, [params, router]);

  if (feed.isPending || allTrips.isPending)
    return <PageLoader className='min-h-[60vh]' />;
  if (feed.isError || allTrips.isError) {
    return (
      <div className='container-app py-16 text-center'>
        <p className='font-semibold'>Chưa tải được trang của bạn.</p>
        <Button
          className='mt-3'
          variant='outline'
          onClick={() => {
            feed.refetch();
            allTrips.refetch();
          }}
        >
          Thử lại
        </Button>
      </div>
    );
  }

  const hasTrips = allTrips.data.items.length > 0;

  const finishTour = () => {
    setTourOpen(false);
    if (!user.tourCompleted) completeTour.mutate();
  };

  const startFromReference = (t: ReferenceTripCard) =>
    fromReference.mutate(t.id, {
      onError: e => toast.error(ApiError.from(e).message),
      onSuccess: trip => router.push(ROUTES.TRIPS.DETAIL(trip.id)),
    });

  return (
    <>
      {hasTrips ? (
        <HomeDashboard
          onOpenForm={() => router.push(ROUTES.TRIPS.NEW)}
          feed={{
            ...feed.data,
            ...homeFocus(allTrips.data.items, invitations.data ?? []),
          }}
        />
      ) : (
        <>
          <section className='relative isolate overflow-hidden bg-[#0B2A44] text-white'>
            <Image
              fill
              alt=''
              priority
              sizes='100vw'
              src='/images/places/ha-long.jpg'
              className='-z-20 object-cover object-[50%_60%]'
            />
            <div className='absolute inset-0 -z-10 bg-[#08223C]/72 md:bg-transparent md:bg-[linear-gradient(90deg,rgba(8,34,60,0.86)_0%,rgba(8,34,60,0.62)_50%,rgba(8,34,60,0.05)_100%)]' />
            <div className='container-app py-12 md:py-20'>
              <p className='mb-3 text-sm font-semibold text-white/90'>
                Chào {givenName(user.fullName)} · {todayLabel()}
              </p>
              <QuickCreate
                suggestions={feed.data.ideaSuggestions}
                onOpenForm={() => router.push(ROUTES.TRIPS.NEW)}
              />
            </div>
          </section>
          <GettingStarted preferencesDone={user.onboarded} />
          <ReferenceTrips onUse={startFromReference} />
        </>
      )}

      {tourOpen && <HomeTour onFinish={finishTour} />}
    </>
  );
}
