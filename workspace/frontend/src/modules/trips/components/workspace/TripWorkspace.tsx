'use client';

import type { PlanSuggestion } from '@/modules/plans/types';

import { useState, useEffect } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { useRouter, useSearchParams } from 'next/navigation';
import { InfoIcon, LockIcon, UserPlusIcon, ArrowLeftIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Badge } from '@/shared/components/ui/badge';
import { formatDateRange } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { ChatPanel } from '@/modules/chat/components/ChatPanel';
import { useKeptPlans } from '@/modules/plans/services/plans.query';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { useTrip, useTripMembers } from '@/modules/trips/services/trips.query';
import { PlaceSuggestions } from '@/modules/places/components/PlaceSuggestions';
import { DeclarationPanel } from '@/modules/declarations/components/DeclarationPanel';
import {
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
} from '@/shared/components/ui/tabs';

import { LedgerTab } from './LedgerTab';
import { TripSidebar } from './TripSidebar';
import { InviteDialog } from './InviteDialog';
import { MapTab, ItineraryTab } from './PlanTabs';
import { TripDetailsDialog } from './TripDetailsDialog';

type PanelTab = 'map' | 'ledger' | 'declare' | 'itinerary';
const PANEL_TABS: { label: string; value: PanelTab }[] = [
  { value: 'itinerary', label: 'Lịch trình' },
  { value: 'map', label: 'Bản đồ' },
  { value: 'declare', label: 'Khai báo' },
  { value: 'ledger', label: 'Chi tiêu' },
];

/**
 * The trip screen (UC-05-0003 step 4): conversation in the middle, plan,
 * map, declaration and spending on the right, trip list on the left. Below
 * `lg` it is one column with a switch between the conversation and the plan.
 */
export function TripWorkspace({ tripId }: { tripId: string }) {
  const router = useRouter();
  const params = useSearchParams();
  const me = useCurrentUser();
  const trip = useTrip(tripId);
  const members = useTripMembers(tripId);
  const plans = useKeptPlans(tripId);

  const tabParam = params.get('tab') as null | PanelTab;
  const tab: PanelTab = PANEL_TABS.some(t => t.value === tabParam)
    ? tabParam!
    : 'itinerary';
  const [view, setView] = useState<'chat' | 'plan'>(tabParam ? 'plan' : 'chat');
  const [planId, setPlanId] = useState<string>();
  // Private to this user until a plan is kept (FR-19).
  const [suggested, setSuggested] = useState<null | PlanSuggestion[]>(null);
  const [details, setDetails] = useState<false | 'info' | 'members'>(false);
  const [invite, setInvite] = useState<false | 'link' | 'people'>(false);

  const setTab = (t: PanelTab) =>
    router.replace(`${ROUTES.TRIPS.TAB(tripId, t)}`, { scroll: false });

  // The user was removed (or the trip is gone): back to the list (UC-05-0003 exception).
  const gone =
    trip.isError && [403, 404].includes(ApiError.from(trip.error).status);
  useEffect(() => {
    if (!gone) return;
    toast.error('Bạn không còn trong chuyến đi này.');
    router.replace(ROUTES.TRIPS.LIST);
  }, [gone, router]);

  const shell = (children: React.ReactNode) => (
    <div className='flex h-[calc(100dvh-61px)] min-h-0 bg-background'>
      <aside
        aria-label='Danh sách chuyến đi'
        className='hidden w-72 shrink-0 border-r bg-card lg:block'
      >
        <TripSidebar activeId={tripId} />
      </aside>
      {children}
    </div>
  );

  if (trip.isPending || gone) {
    return shell(
      <div className='flex-1 space-y-4 p-6'>
        <Skeleton className='h-12 w-1/2' />
        <Skeleton className='h-64' />
      </div>
    );
  }
  if (trip.isError) {
    return shell(
      <div className='grid flex-1 place-items-center p-6 text-center'>
        <div>
          <p className='mb-2 font-semibold'>Chưa tải được chuyến đi.</p>
          <Button variant='outline' onClick={() => trip.refetch()}>
            Mở lại
          </Button>
        </div>
      </div>
    );
  }

  const t = trip.data;
  const memberList = members.data ?? [];
  const readOnly = t.archived || t.status === 'ended';
  const canManage = t.myRole !== 'member' && !readOnly;
  const dates = t.startDate
    ? formatDateRange(t.startDate, t.endDate)
    : 'Chưa chọn ngày';

  return shell(
    <>
      <section
        className={cn(
          'min-w-0 flex-1 flex-col',
          view === 'chat' ? 'flex' : 'hidden',
          'lg:flex'
        )}
      >
        <header className='flex items-center gap-3 border-b bg-card px-4 py-3'>
          <Button
            asChild
            size='icon-sm'
            variant='ghost'
            className='lg:hidden'
            aria-label='Về danh sách chuyến đi'
          >
            <Link href={ROUTES.TRIPS.LIST}>
              <ArrowLeftIcon />
            </Link>
          </Button>
          <div className='min-w-0 flex-1'>
            <h1 className='flex items-center gap-2 text-lg leading-tight font-bold tracking-[-0.01em]'>
              <span className='truncate'>{t.name}</span>
              {t.archived ? (
                <Badge size='sm' variant='secondary'>
                  Đã lưu trữ
                </Badge>
              ) : (
                t.status === 'ended' && (
                  <Badge size='sm' variant='secondary'>
                    Đã kết thúc
                  </Badge>
                )
              )}
            </h1>
            <p className='truncate text-xs text-muted-foreground'>
              {dates} ·{' '}
              <span className='font-semibold text-primary'>
                {t.confirmedCount}/{t.members.length} đã khai báo
              </span>
            </p>
          </div>
          <button
            aria-label='Xem thành viên'
            onClick={() => setDetails('members')}
            className='rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring'
          >
            <AvatarStack max={4} size='sm' users={t.members} />
          </button>
          {canManage && (
            <Button
              size='sm'
              variant='outline'
              onClick={() => setInvite('people')}
            >
              <UserPlusIcon />
              <span className='hidden sm:inline'>Mời</span>
            </Button>
          )}
          <Button
            size='icon-sm'
            variant='outline'
            aria-label='Thông tin chuyến đi'
            onClick={() => setDetails('info')}
          >
            <InfoIcon />
          </Button>
        </header>

        {/* Below lg the plan column is a separate view. */}
        <div
          role='tablist'
          aria-label='Chế độ xem'
          className='grid grid-cols-2 border-b bg-card lg:hidden'
        >
          {(['chat', 'plan'] as const).map(v => (
            <button
              key={v}
              role='tab'
              aria-selected={view === v}
              onClick={() => setView(v)}
              className={cn(
                'py-2.5 text-sm font-semibold',
                view === v
                  ? 'border-b-2 border-primary text-primary'
                  : 'text-muted-foreground'
              )}
            >
              {v === 'chat' ? 'Hội thoại' : 'Kế hoạch'}
            </button>
          ))}
        </div>

        <div className='min-h-0 flex-1'>
          <ChatPanel
            me={me}
            tripId={tripId}
            tripName={t.name}
            readOnly={readOnly}
            members={memberList}
            plans={plans.data ?? []}
            canCloseAnyPoll={t.myRole !== 'member'}
            onOpenDeclareTab={() => {
              setTab('declare');
              setView('plan');
            }}
            onOpenPlan={id => {
              setPlanId(id);
              setTab('itinerary');
              setView('plan');
            }}
            readOnlyReason={
              t.archived
                ? 'Chuyến đi đã được lưu trữ. Hội thoại chỉ để xem lại.'
                : 'Chuyến đi đã kết thúc. Hội thoại chỉ để xem lại.'
            }
          />
        </div>
      </section>

      <aside
        className={cn(
          'w-full shrink-0 flex-col border-l bg-card lg:w-[380px] xl:w-[420px]',
          view === 'plan' ? 'flex' : 'hidden',
          'lg:flex'
        )}
      >
        <Tabs
          value={tab}
          onValueChange={v => setTab(v as PanelTab)}
          className='flex min-h-0 flex-1 flex-col gap-0'
        >
          <TabsList className='h-auto w-full justify-start rounded-none border-b bg-transparent p-0'>
            {PANEL_TABS.map(p => (
              <TabsTrigger
                key={p.value}
                value={p.value}
                className='flex-1 rounded-none border-0 border-b-2 border-transparent py-3 data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:text-primary data-[state=active]:shadow-none'
              >
                {p.label}
              </TabsTrigger>
            ))}
          </TabsList>
          <div className='min-h-0 flex-1 overflow-y-auto bg-background p-4'>
            <TabsContent value='itinerary'>
              <ItineraryTab
                meId={me.id}
                tripId={tripId}
                planId={planId}
                role={t.myRole}
                readOnly={readOnly}
                tripStatus={t.status}
                suggestions={suggested}
                onSelectPlan={setPlanId}
                onSuggestions={setSuggested}
                onOpenDeclare={() => setTab('declare')}
              />
            </TabsContent>
            <TabsContent value='map'>
              <MapTab
                tripId={tripId}
                planId={planId}
                onSelectPlan={setPlanId}
              />
              <PlaceSuggestions
                tripId={tripId}
                readOnly={readOnly}
                onOpenDeclare={() => setTab('declare')}
              />
            </TabsContent>
            <TabsContent value='declare'>
              <DeclarationPanel
                tripId={tripId}
                readOnly={readOnly}
                canRemind={t.myRole !== 'member'}
              />
            </TabsContent>
            <TabsContent value='ledger'>
              <LedgerTab tripId={tripId} />
            </TabsContent>
          </div>
        </Tabs>
        {readOnly && (
          <p className='flex items-center gap-2 border-t bg-secondary px-4 py-2 text-xs text-muted-foreground'>
            <LockIcon className='size-3.5' />{' '}
            {t.archived
              ? 'Chuyến đi đã lưu trữ, chỉ xem.'
              : 'Chuyến đi đã kết thúc, chỉ xem.'}
          </p>
        )}
      </aside>

      <TripDetailsDialog
        trip={t}
        readOnly={readOnly}
        members={memberList}
        tab={details || 'info'}
        open={details !== false}
        onTabChange={setDetails}
        onInvite={() => setInvite('people')}
        onOpenChange={o => !o && setDetails(false)}
      />
      <InviteDialog
        tripId={tripId}
        tripName={t.name}
        open={invite !== false}
        onTabChange={setInvite}
        tab={invite || 'people'}
        onOpenChange={o => !o && setInvite(false)}
      />
    </>
  );
}
