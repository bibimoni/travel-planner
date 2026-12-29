'use client';

import type { PlanSuggestion } from '@/modules/plans/types';
import type { AssistantSuggestions } from '@/modules/assistant-mock/types';

import { useRef, useState, useEffect } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { useRouter, usePathname, useSearchParams } from 'next/navigation';
import { useQuery, type Updater, useQueryClient } from '@tanstack/react-query';
import {
  XIcon,
  LockIcon,
  MapPinIcon,
  UserPlusIcon,
  SparklesIcon,
  CalendarIcon,
  ArrowLeftIcon,
  NavigationIcon,
  MessageSquareIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Badge } from '@/shared/components/ui/badge';
import { isGinTripId } from '@/modules/trips/tripId';
import { LiveDot } from '@/shared/components/LiveDot';
import { formatDateRange } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { ChatPanel } from '@/modules/chat/components/ChatPanel';
import { TripCover } from '@/modules/trips/components/TripCover';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { destinationPhoto } from '@/modules/trips/components/coverFallback';
import { countdown, STATE_STYLE } from '@/modules/trips/components/TripCard';
import { useTrip, useTripMembers } from '@/modules/trips/services/trips.query';
import { PlaceSuggestions } from '@/modules/places/components/PlaceSuggestions';
import { SuggestDialog } from '@/modules/assistant-mock/components/SuggestDialog';
import { ResuggestionWatcher } from '@/modules/chat/components/ResuggestionWatcher';
import { DeclarationPanel } from '@/modules/declarations/components/DeclarationPanel';
import {
  tripStatus,
  suggestBlocker,
} from '@/modules/trips/components/tripStatus';
import { AssistantChatPanel } from '@/modules/assistant-mock/components/AssistantChatPanel';
import { useRefreshSuggestions } from '@/modules/assistant-mock/services/suggestions.refresh';
import {
  useKeptPlans,
  useSuggestFromSolver,
} from '@/modules/plans/services/plans.query';
import {
  Tabs,
  TabsList,
  TabsContent,
  TabsTrigger,
} from '@/shared/components/ui/tabs';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/shared/components/ui/tooltip';
import { GroupDeclarationStatus } from '@/modules/declarations/components/GroupDeclarationStatus';
import {
  Sheet,
  SheetTitle,
  SheetContent,
  SheetDescription,
} from '@/shared/components/ui/sheet';
import {
  AssistantPlanResults,
  useAssistantKeptPlans,
} from '@/modules/assistant-mock/components/AssistantPlanResults';
import {
  hideSuggestions,
  restoreSuggestions,
  rememberSolverSuggestions,
} from '@/modules/assistant-mock/services/suggestions.restore';

import { GinMapTab } from './GinMapTab';
import { LedgerTab } from './LedgerTab';
import { TripSidebar } from './TripSidebar';
import { MapTab, ItineraryTab } from './PlanTabs';
import { TripDetailsDialog } from './TripDetailsDialog';
import { PendingList, InviteDialog } from './InviteDialog';
import { TripDateRangeEditor } from './TripDateRangeEditor';
import { TripProgress, OpenPollCard } from './TripOverview';

type Tab = 'map' | 'ledger' | 'members' | 'declare' | 'itinerary';
type ConversationTab = 'ai' | 'group';
const TABS: { value: Tab; label: string }[] = [
  { value: 'itinerary', label: 'Lịch trình' },
  { value: 'map', label: 'Bản đồ' },
  { value: 'declare', label: 'Khai báo' },
  { value: 'ledger', label: 'Chi tiêu' },
  { value: 'members', label: 'Thông tin' },
];

const card = 'rounded-lg border bg-card shadow-card';

/**
 * The trip screen (UI design 2page/3page, UC-05-0003 step 4): trip list on the
 * left (collapsible), the trip itself with its tabs in the middle, and the
 * conversation as a sidebar on the right that opens and closes.
 */
export function TripWorkspace({ tripId }: { tripId: string }) {
  const router = useRouter();
  const params = useSearchParams();
  const me = useCurrentUser();
  const trip = useTrip(tripId);
  const members = useTripMembers(tripId);
  const ginTrip = isGinTripId(tripId);
  const plans = useKeptPlans(tripId, !ginTrip);
  const kept = useAssistantKeptPlans(tripId, ginTrip);
  const wide = useMediaQuery('(min-width: 1024px)');

  // Everything is addressable by URL (sitemap "Màn hình chuyến đi"):
  // The chat panel uses ?chat=1 for the group and ?chat=ai for the assistant.
  const pathname = usePathname();
  const [seg0 = '', seg1 = ''] = pathname.split('/').slice(3);
  const tab: Tab = TABS.some(t => t.value === seg0)
    ? (seg0 as Tab)
    : seg0 === 'info'
      ? 'members'
      : 'itinerary';
  const chatParam = params.get('chat');
  const conversationTab: ConversationTab =
    ginTrip && chatParam === 'ai' ? 'ai' : 'group';
  const chatOpen =
    seg0 === 'chat' || chatParam === '1' || conversationTab === 'ai';
  const suggesting = tab === 'itinerary' && seg1 === 'suggest';
  const showResults = tab === 'itinerary' && seg1 === 'results';
  const details: false | 'info' = seg0 === 'info' ? 'info' : false;
  const invite: false | 'link' | 'people' =
    tab === 'members' && seg1 === 'invite'
      ? params.get('mode') === 'link'
        ? 'link'
        : 'people'
      : false;
  const declareStep =
    tab === 'declare' && seg1 === 'review' ? 'review' : 'form';

  const [listCollapsed, setListCollapsed] = useState(false);
  const [editingDates, setEditingDates] = useState(false);
  const [aiOpened, setAIOpened] = useState(chatParam === 'ai');
  const [planId, setPlanId] = useState<string>();
  // Private to this user until a plan is kept (FR-19).
  const [suggested, setSuggested] = useState<null | PlanSuggestion[]>(null);
  // Cached across pages; after a reload it is rebuilt from the request history.
  const client = useQueryClient();
  const refreshSuggestions = useRefreshSuggestions(tripId);
  // Not under ['trips', tripId]: refreshing the trip would replace these with the last AI ones.
  const resultKey = ['assistant-result', tripId, me.id];
  const assistantResult =
    useQuery<null | AssistantSuggestions>({
      gcTime: Infinity,
      enabled: ginTrip,
      queryKey: resultKey,
      staleTime: Infinity,
      queryFn: () => restoreSuggestions(tripId, me.id),
    }).data ?? null;
  const setAssistantResult = (
    next: Updater<null | AssistantSuggestions, null | AssistantSuggestions>
  ) =>
    client.setQueryData<null | AssistantSuggestions>(resultKey, current =>
      typeof next === 'function' ? next(current ?? null) : next
    );

  const base = `/trips/${tripId}`;
  const go = (
    path: string,
    opts?: { replace?: boolean; chat?: false | ConversationTab }
  ) => {
    const chat = opts?.chat ?? (chatOpen && conversationTab);
    const suffix = chat
      ? `${path.includes('?') ? '&' : '?'}chat=${chat === 'ai' ? 'ai' : '1'}`
      : '';
    const url = `${base}${path}${suffix}`;
    if (opts?.replace) router.replace(url, { scroll: false });
    else router.push(url, { scroll: false });
  };
  const setTab = (t: Tab) => go(`/${t}`);
  const chatPath =
    seg0 === 'chat' || !seg0 ? '/itinerary' : pathname.slice(base.length);
  const selectConversation = (chat: ConversationTab) => {
    if (chat === 'ai') setAIOpened(true);
    go(chatPath, { chat, replace: true });
  };
  const setChatOpen = (open: boolean | ((o: boolean) => boolean)) => {
    const next = typeof open === 'function' ? open(chatOpen) : open;
    go(chatPath, { replace: true, chat: next && conversationTab });
  };
  // Results arrive just before the dialog closes: land on "Kết quả gợi ý".
  const toResults = useRef(false);
  const setSuggesting = (open: boolean) => {
    if (open) return go('/itinerary/suggest');
    go(toResults.current ? '/itinerary/results' : '/itinerary', {
      replace: true,
    });
    toResults.current = false;
  };
  const onSuggestions = (list: null | PlanSuggestion[]) => {
    setSuggested(list);
    toResults.current = !!list;
    if (!list && showResults) go('/itinerary', { replace: true });
  };
  const setInvite = (mode: false | 'link' | 'people') =>
    go(
      mode
        ? `/members/invite${mode === 'link' ? '?mode=link' : ''}`
        : '/members',
      { replace: !mode }
    );
  const setDetails = (d: false | 'info' | 'members') =>
    go(d === 'info' ? '/info' : '/members', { replace: !d });
  // The solver takes up to a minute, and the person may have gone elsewhere meanwhile.
  const onPage = (path: string) => window.location.pathname === base + path;
  const suggest = useSuggestFromSolver(tripId, {
    onError: error => {
      if (!onPage('/itinerary/suggest')) toast.error(error.message);
    },
    onResult: found => {
      rememberSolverSuggestions(
        me.id,
        tripId,
        found.map(plan => plan.id)
      );
      setAssistantResult({ answer: '', plans: found });
      if (onPage('/itinerary/suggest') || onPage('/itinerary'))
        go('/itinerary/results', { replace: true });
      else
        toast.success('Đã có phương án gợi ý.', {
          action: {
            label: 'Xem',
            onClick: () => router.push(`${base}/itinerary/results`),
          },
        });
    },
  });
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
        className={cn(
          'hidden shrink-0 border-r bg-card transition-[width] lg:block',
          listCollapsed ? 'w-16' : 'w-72'
        )}
      >
        <TripSidebar
          activeId={tripId}
          collapsed={listCollapsed}
          onToggle={() => setListCollapsed(c => !c)}
        />
      </aside>
      {children}
    </div>
  );

  if (trip.isPending || gone) {
    return shell(
      <div className='flex-1 space-y-4 p-6'>
        <Skeleton className='h-44' />
        <Skeleton className='h-10 w-1/2' />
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
            Thử lại
          </Button>
        </div>
      </div>
    );
  }

  const t = trip.data;
  const memberList = members.data ?? [];
  const readOnly = t.archived || t.status === 'ended';
  const blocker = suggestBlocker(t);
  const canManage = t.myRole !== 'member' && !readOnly;
  const dates = t.startDate
    ? formatDateRange(t.startDate, t.endDate)
    : 'Chưa chọn ngày';
  const keptCount = (ginTrip ? kept.data : plans.data)?.length ?? 0;
  const cd = countdown(t);
  const cover = t.coverUrl ?? destinationPhoto(t.name, t.id);

  const groupChat = (
    <ChatPanel
      me={me}
      tripId={tripId}
      tripName={t.name}
      readOnly={readOnly}
      members={memberList}
      canCloseAnyPoll={t.myRole !== 'member'}
      onOpenDeclareTab={() => setTab('declare')}
      plans={(ginTrip ? kept.data : plans.data) ?? []}
      onOpenPlan={id => {
        setPlanId(id);
        setTab('itinerary');
      }}
      readOnlyReason={
        t.archived
          ? 'Chuyến đi đã được lưu trữ. Hội thoại chỉ để xem lại.'
          : 'Chuyến đi đã kết thúc. Hội thoại chỉ để xem lại.'
      }
    />
  );
  const chat = (
    <Tabs
      value={conversationTab}
      className='h-full min-h-0 gap-0'
      onValueChange={value =>
        selectConversation(value === 'ai' ? 'ai' : 'group')
      }
    >
      {(aiOpened || conversationTab === 'ai') && (
        <TabsList
          variant='line'
          aria-label='Hội thoại'
          className='w-full shrink-0 justify-start rounded-none border-b px-2'
        >
          <TabsTrigger value='group' className='flex-none px-3'>
            Nhóm
          </TabsTrigger>
          <TabsTrigger value='ai' className='flex-none px-3'>
            HarmoTrek AI
          </TabsTrigger>
        </TabsList>
      )}
      <TabsContent
        forceMount
        value='group'
        className='min-h-0 data-[state=inactive]:hidden'
      >
        {groupChat}
      </TabsContent>
      {ginTrip && (aiOpened || conversationTab === 'ai') && (
        <TabsContent
          forceMount
          value='ai'
          className='min-h-0 data-[state=inactive]:hidden'
        >
          <AssistantChatPanel
            tripId={tripId}
            readOnly={readOnly}
            visible={conversationTab === 'ai'}
          />
        </TabsContent>
      )}
    </Tabs>
  );
  const chatHeader = (
    <div className='flex min-w-0 flex-1 items-center justify-between gap-2'>
      <div className='min-w-0'>
        <p className='font-bold'>Hội thoại</p>
        <p className='truncate text-xs text-muted-foreground'>
          {t.members.length} thành viên
        </p>
      </div>
      {ginTrip && (
        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              size='icon-sm'
              variant='ghost'
              aria-label='Hỏi HarmoTrek AI'
              aria-pressed={conversationTab === 'ai'}
              onClick={() => selectConversation('ai')}
              className={cn(
                conversationTab === 'ai' && 'bg-primary-tint text-primary'
              )}
            >
              <SparklesIcon />
            </Button>
          </TooltipTrigger>
          <TooltipContent>Hỏi HarmoTrek AI</TooltipContent>
        </Tooltip>
      )}
    </div>
  );

  return shell(
    <>
      <main className='min-w-0 flex-1 overflow-y-auto'>
        <div className='@container mx-auto max-w-6xl space-y-5 px-4 pt-4 pb-8 lg:px-6 lg:pt-5'>
          {/* Compact trip header */}
          <header className='relative isolate overflow-hidden rounded-xl bg-ink text-white'>
            <div className='absolute inset-0 -z-20'>
              {cover ? (
                <TripCover
                  name=''
                  priority
                  src={cover}
                  sizes='(min-width: 1024px) 60vw, 100vw'
                />
              ) : (
                <div className='absolute inset-0 bg-[radial-gradient(110%_140%_at_0%_0%,#1FABEC_0%,#0B72B9_40%,#0B2A44_100%)]' />
              )}
            </div>
            <div className='absolute inset-0 -z-10 bg-[linear-gradient(90deg,rgba(8,22,40,0.88)_0%,rgba(8,22,40,0.58)_55%,rgba(8,22,40,0.28)_100%),linear-gradient(180deg,rgba(8,22,40,0.1)_0%,rgba(8,22,40,0.55)_100%)]' />
            <div className='flex min-h-[120px] flex-col justify-between gap-3 px-5 py-4 md:min-h-[136px] md:flex-row md:items-end md:justify-between md:px-6 md:py-5'>
              <div className='min-w-0 space-y-1.5'>
                <div className='flex flex-wrap items-center gap-2'>
                  <Link
                    href={ROUTES.TRIPS.LIST}
                    aria-label='Về danh sách chuyến đi'
                    className='inline-grid size-8 place-items-center rounded-full bg-white/15 backdrop-blur-sm transition-colors hover:bg-white/25 lg:hidden'
                  >
                    <ArrowLeftIcon className='size-4' />
                  </Link>
                  <span className='inline-flex items-center gap-1.5 rounded-full bg-white/15 px-2.5 py-0.5 text-xs font-semibold tracking-wide uppercase backdrop-blur-sm'>
                    {t.status === 'ongoing' ? (
                      <LiveDot />
                    ) : (
                      <span
                        className={cn(
                          'size-2 rounded-full',
                          STATE_STYLE[t.status].dot
                        )}
                      />
                    )}
                    {tripStatus(t).label.split(' · ')[0]}
                  </span>
                  {cd && (
                    <span className='tnum rounded-full bg-white/15 px-2.5 py-0.5 text-xs font-semibold backdrop-blur-sm'>
                      {cd.label} {cd.value}
                      {cd.unit}
                    </span>
                  )}
                  {t.archived ? (
                    <Badge size='sm' variant='overlay'>
                      Đã lưu trữ
                    </Badge>
                  ) : (
                    t.status === 'ended' && (
                      <Badge size='sm' variant='overlay'>
                        Đã kết thúc
                      </Badge>
                    )
                  )}
                </div>
                <h1 className='truncate text-2xl leading-tight font-bold tracking-[-0.02em] md:text-[28px]'>
                  {t.name}
                </h1>
                <p className='flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-white/85 sm:text-sm'>
                  {!t.startDate && canManage && !t.scheduleId ? (
                    <button
                      type='button'
                      onClick={() => setTab('declare')}
                      className='inline-flex items-center gap-1 rounded-full bg-white/15 px-2 py-0.5 font-semibold text-white transition-colors hover:bg-white/25'
                    >
                      <CalendarIcon className='size-3.5' />
                      Chọn ngày đi
                    </button>
                  ) : (
                    <span>{dates}</span>
                  )}
                  {t.location && (
                    <>
                      <span aria-hidden='true' className='text-white/45'>
                        ·
                      </span>
                      <span>{t.location}</span>
                    </>
                  )}
                  <span aria-hidden='true' className='text-white/45'>
                    ·
                  </span>
                  <span className='tnum'>
                    {t.confirmedCount}/{t.members.length} đã xác nhận khai báo
                  </span>
                </p>
              </div>
              <div className='flex shrink-0 items-center gap-2.5'>
                <button
                  aria-label='Xem thành viên'
                  onClick={() => setTab('members')}
                  className='rounded-full outline-none focus-visible:ring-2 focus-visible:ring-white'
                >
                  <AvatarStack max={4} size='sm' users={t.members} />
                </button>
                {t.status === 'ongoing' && !t.archived && (
                  <Button asChild size='sm' variant='kinetic'>
                    <Link href={ROUTES.TRIPS.LIVE(tripId)}>
                      <NavigationIcon /> Theo dõi
                    </Link>
                  </Button>
                )}
                {canManage && (
                  <Button
                    size='sm'
                    variant='outline'
                    onClick={() => setInvite('people')}
                    className='border-transparent bg-white text-foreground hover:bg-white/90'
                  >
                    <UserPlusIcon /> Mời bạn
                  </Button>
                )}
              </div>
            </div>
          </header>

          {readOnly && (
            <p className='flex items-center gap-2 rounded-lg border bg-secondary/60 px-3.5 py-2.5 text-sm text-muted-foreground'>
              <LockIcon className='size-4 shrink-0' />
              {t.archived
                ? 'Chuyến đi đã lưu trữ: hội thoại, lịch trình và sổ chi tiêu chỉ để xem lại.'
                : 'Chuyến đi đã kết thúc: hội thoại và lịch trình chỉ để xem lại. Sổ chi tiêu vẫn mở để thanh toán.'}
            </p>
          )}

          {/* Sticky tabs + conversation toggle */}
          <div className='sticky top-0 z-20 -mx-4 flex items-center gap-3 border-b bg-background/95 px-4 backdrop-blur-sm lg:-mx-6 lg:px-6'>
            <nav
              role='tablist'
              aria-label='Chuyến đi'
              className='-mb-px flex min-w-0 flex-1 gap-1 overflow-x-auto'
            >
              {TABS.map(x => (
                <button
                  role='tab'
                  key={x.value}
                  aria-selected={tab === x.value}
                  onClick={() => setTab(x.value)}
                  className={cn(
                    'shrink-0 border-b-2 px-3.5 py-3 text-sm font-semibold transition-colors',
                    tab === x.value
                      ? 'border-primary text-primary'
                      : 'border-transparent text-muted-foreground hover:text-foreground'
                  )}
                >
                  {x.label}
                </button>
              ))}
            </nav>
            <Button
              size='sm'
              variant='outline'
              aria-pressed={chatOpen}
              onClick={() => setChatOpen(o => !o)}
              className={cn(
                'my-1.5 shrink-0',
                chatOpen && 'border-primary bg-primary-tint-soft text-primary'
              )}
            >
              <MessageSquareIcon />
              {chatOpen ? 'Ẩn hội thoại' : 'Hội thoại'}
              {!chatOpen && t.hasUnread && (
                <span
                  aria-label='Có tin mới'
                  className='size-2 rounded-full bg-kinetic'
                />
              )}
            </Button>
          </div>

          {tab === 'itinerary' && (
            <div className='space-y-5'>
              {showResults &&
                !(ginTrip ? assistantResult : suggested) &&
                !readOnly &&
                !blocker && (
                  <p className='rounded-lg border border-private/30 bg-private-tint p-3 text-sm text-private'>
                    Kết quả gợi ý trước đó chỉ lưu trong phiên làm việc.{' '}
                    <button
                      className='font-bold underline'
                      onClick={() => setSuggesting(true)}
                    >
                      Tạo gợi ý mới
                    </button>{' '}
                    để xem lại.
                  </p>
                )}
              <TripProgress
                trip={t}
                keptCount={keptCount}
                suggesting={suggest.isPending}
                onDeclare={() => setTab('declare')}
                onSuggest={() => setSuggesting(true)}
              />
              <div className='grid items-start gap-5 @4xl:grid-cols-[minmax(0,1fr)_320px]'>
                <section className={cn(card, 'p-4 lg:p-5')}>
                  {ginTrip ? (
                    <AssistantPlanResults
                      trip={t}
                      readOnly={readOnly}
                      suggestBlocker={blocker}
                      result={assistantResult}
                      onSuggest={() => setSuggesting(true)}
                      onHide={() => {
                        hideSuggestions(
                          me.id,
                          tripId,
                          assistantResult?.plans.map(plan => plan.id) ?? []
                        );
                        setAssistantResult(null);
                      }}
                      onPlanKept={plan =>
                        setAssistantResult(
                          current =>
                            current && {
                              ...current,
                              plans: current.plans.map(item =>
                                item.id === plan.id ? plan : item
                              ),
                            }
                        )
                      }
                    />
                  ) : (
                    <ItineraryTab
                      meId={me.id}
                      tripId={tripId}
                      planId={planId}
                      role={t.myRole}
                      readOnly={readOnly}
                      tripStatus={t.status}
                      suggestions={suggested}
                      suggestBlocker={blocker}
                      onSelectPlan={setPlanId}
                      onSuggestions={onSuggestions}
                      onSuggestingChange={setSuggesting}
                      suggesting={suggesting && !blocker}
                      onOpenDeclare={() => setTab('declare')}
                    />
                  )}
                </section>
                <div className='space-y-4'>
                  <OpenPollCard
                    tripId={tripId}
                    onOpenChat={() => setChatOpen(true)}
                  />
                  <section className={cn(card, 'p-4')}>
                    <GroupDeclarationStatus
                      tripId={tripId}
                      canRemind={t.myRole !== 'member' && !readOnly}
                    />
                  </section>
                </div>
              </div>
            </div>
          )}

          {tab === 'map' && (
            <div className='space-y-4'>
              {ginTrip ? (
                <GinMapTab
                  tripId={tripId}
                  planId={planId}
                  onSelectPlan={setPlanId}
                />
              ) : (
                <MapTab
                  tripId={tripId}
                  planId={planId}
                  onSelectPlan={setPlanId}
                />
              )}
              <PlaceSuggestions
                tripId={tripId}
                readOnly={readOnly}
                onOpenDeclare={() => setTab('declare')}
              />
            </div>
          )}

          {tab === 'declare' && (
            <DeclarationPanel
              tripId={tripId}
              step={declareStep}
              readOnly={readOnly}
              canRemind={t.myRole !== 'member'}
              onStepChange={st =>
                go(st === 'review' ? '/declare/review' : '/declare')
              }
            />
          )}

          {tab === 'ledger' && (
            <section className={cn(card, 'max-w-3xl p-4 lg:p-5')}>
              <LedgerTab tripId={tripId} />
            </section>
          )}

          {tab === 'members' && (
            <div className='grid items-start gap-5 @4xl:grid-cols-[minmax(0,1fr)_320px]'>
              <TripDetailsDialog
                open
                inline
                trip={t}
                tab='members'
                readOnly={readOnly}
                members={memberList}
                onTabChange={() => {}}
                onOpenChange={() => {}}
                onInvite={() => setInvite('people')}
              />
              <div className='space-y-4'>
                <PendingList tripId={tripId} className={cn(card, 'p-4')} />
                <section className={cn(card, 'p-4')}>
                  <div className='mb-3 flex items-center justify-between'>
                    <h2 className='font-bold'>Thông tin chuyến đi</h2>
                    {t.myRole !== 'member' && !t.archived && (
                      <button
                        onClick={() => setDetails('info')}
                        className='text-sm font-bold text-primary hover:underline'
                      >
                        Sửa
                      </button>
                    )}
                  </div>
                  <dl className='space-y-3 text-sm'>
                    <div className='flex gap-3'>
                      <CalendarIcon className='mt-0.5 size-4 shrink-0 text-primary' />
                      <div className='min-w-0 flex-1'>
                        <div className='flex items-center justify-between gap-2'>
                          <dt className='text-xs text-muted-foreground'>
                            Thời gian
                          </dt>
                          {canManage && !t.scheduleId && !editingDates && (
                            <button
                              type='button'
                              onClick={() => setEditingDates(true)}
                              className='text-xs font-semibold text-primary hover:underline'
                            >
                              {t.startDate ? 'Đổi ngày' : 'Đặt ngày'}
                            </button>
                          )}
                        </div>
                        {editingDates && canManage && !t.scheduleId ? (
                          <TripDateRangeEditor
                            trip={t}
                            className='mt-2'
                            onSaved={() => setEditingDates(false)}
                            onCancel={() => setEditingDates(false)}
                          />
                        ) : (
                          <dd className='font-semibold'>{dates}</dd>
                        )}
                      </div>
                    </div>
                    {t.location && (
                      <div className='flex gap-3'>
                        <MapPinIcon className='mt-0.5 size-4 shrink-0 text-primary' />
                        <div>
                          <dt className='text-xs text-muted-foreground'>
                            Địa điểm
                          </dt>
                          <dd className='font-semibold'>{t.location}</dd>
                        </div>
                      </div>
                    )}
                    <div className='border-t pt-3'>
                      <dt className='text-xs text-muted-foreground'>Mô tả</dt>
                      <dd className='whitespace-pre-wrap'>
                        {t.description || (
                          <span className='text-muted-foreground'>
                            Chưa có mô tả.
                          </span>
                        )}
                      </dd>
                    </div>
                  </dl>
                </section>
              </div>
            </div>
          )}
        </div>
      </main>

      {ginTrip && (
        <ResuggestionWatcher
          tripId={tripId}
          onResuggested={refreshSuggestions}
        />
      )}

      {/* Conversation: sidebar on wide screens, a sheet below lg. */}
      {wide ? (
        chatOpen && (
          <aside
            aria-label='Hội thoại'
            className='flex w-[400px] shrink-0 flex-col border-l bg-card xl:w-[440px]'
          >
            <div className='flex items-center justify-between gap-2 border-b px-4 py-3'>
              {chatHeader}
              <Button
                size='icon-sm'
                variant='ghost'
                aria-label='Đóng hội thoại'
                onClick={() => setChatOpen(false)}
              >
                <XIcon />
              </Button>
            </div>
            <div className='min-h-0 flex-1'>{chat}</div>
          </aside>
        )
      ) : (
        <Sheet open={chatOpen} onOpenChange={setChatOpen}>
          <SheetContent
            side='right'
            className='flex w-full flex-col gap-0 p-0 sm:max-w-md'
          >
            <div className='border-b px-4 py-3 pr-12'>
              <SheetTitle className='sr-only'>Hội thoại</SheetTitle>
              <SheetDescription className='sr-only'>
                Hội thoại của {t.name}
              </SheetDescription>
              {chatHeader}
            </div>
            <div className='min-h-0 flex-1'>{chat}</div>
          </SheetContent>
        </Sheet>
      )}

      {ginTrip && suggesting && !readOnly && !blocker && (
        <SuggestDialog
          tripId={tripId}
          suggest={suggest}
          onClose={() => go('/itinerary', { replace: true })}
          onAskAI={() => {
            setAIOpened(true);
            go('/itinerary', { chat: 'ai', replace: true });
          }}
        />
      )}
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
