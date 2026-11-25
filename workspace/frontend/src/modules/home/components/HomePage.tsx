'use client';

import type { ReferenceTripCard } from '@/modules/community/types';

import { useState, useEffect } from 'react';

import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { PageLoader } from '@/shared/components/PageLoader';
import { givenName, todayLabel } from '@/shared/lib/format';
import { useTrips } from '@/modules/trips/services/trips.query';
import { useHomeFeed } from '@/modules/home/services/home.query';
import { CreateTripDialog } from '@/modules/trips/components/CreateTripDialog';
import {
  useCurrentUser,
  useCompleteTour,
} from '@/modules/auth/services/auth.query';

import { HomeTour } from './HomeTour';
import { QuickCreate } from './QuickCreate';
import { HomeDashboard } from './HomeDashboard';
import { GettingStarted } from './GettingStarted';
import { ReferenceTrips } from './ReferenceTrips';

/** /home: first-time layout for accounts with no trips, dashboard otherwise. */
export function HomePage() {
  const router = useRouter();
  const params = useSearchParams();
  const user = useCurrentUser();
  const feed = useHomeFeed();
  const allTrips = useTrips({});
  const completeTour = useCompleteTour();

  const [formOpen, setFormOpen] = useState(params.get('create') === '1');
  const [prefill, setPrefill] = useState<{
    name?: string;
    description?: string;
  }>();
  const [tourOpen, setTourOpen] = useState(
    !user.tourCompleted || params.get('tour') === '1'
  );

  // Clean `?create=` / `?tour=` from the address once consumed.
  useEffect(() => {
    if (params.get('create') || params.get('tour'))
      router.replace(ROUTES.DASHBOARD, { scroll: false });
  }, [params, router]);

  if (feed.isPending || allTrips.isPending)
    return <PageLoader className='min-h-[60vh]' />;
  if (feed.isError || allTrips.isError) {
    return (
      <div className='container-app py-16 text-center'>
        <p className='font-semibold'>Chưa tải được trang của bạn.</p>
        <button
          className='mt-2 text-primary underline'
          onClick={() => {
            feed.refetch();
            allTrips.refetch();
          }}
        >
          Thử lại
        </button>
      </div>
    );
  }

  const hasTrips = allTrips.data.items.length > 0;

  const finishTour = () => {
    setTourOpen(false);
    if (!user.tourCompleted) completeTour.mutate();
  };

  const useReference = (t: ReferenceTripCard) => {
    setPrefill({
      name: t.title,
      description: `Bắt đầu từ chuyến đi tham khảo: ${t.title}.`,
    });
    setFormOpen(true);
  };

  return (
    <>
      {hasTrips ? (
        <HomeDashboard
          feed={feed.data}
          onOpenForm={() => {
            setPrefill(undefined);
            setFormOpen(true);
          }}
        />
      ) : (
        <>
          <section className='container-app py-12 md:py-16'>
            <p className='mb-3 text-sm font-semibold text-muted-foreground'>
              Chào {givenName(user.fullName)} · {todayLabel()}
            </p>
            <QuickCreate
              suggestions={feed.data.ideaSuggestions}
              onOpenForm={() => {
                setPrefill(undefined);
                setFormOpen(true);
              }}
            />
          </section>
          <GettingStarted preferencesDone={user.onboarded} />
          <ReferenceTrips onUse={useReference} />
        </>
      )}

      <CreateTripDialog
        open={formOpen}
        defaults={prefill}
        onOpenChange={setFormOpen}
      />
      {tourOpen && <HomeTour onFinish={finishTour} />}
    </>
  );
}
