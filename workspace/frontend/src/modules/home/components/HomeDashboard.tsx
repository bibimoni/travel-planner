'use client';

import type { HomeFeed } from '@/modules/home/types';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import {
  MapPinIcon,
  SearchIcon,
  CalendarIcon,
  MailOpenIcon,
  CloudRainIcon,
  ArrowRightIcon,
  ClipboardCheckIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Badge } from '@/shared/components/ui/badge';
import { LiveDot } from '@/shared/components/LiveDot';
import { Button } from '@/shared/components/ui/button';
import { useCountUp } from '@/shared/hooks/useCountUp';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { TripRow } from '@/modules/trips/components/TripRow';
import { useTrips } from '@/modules/trips/services/trips.query';
import { TripCover } from '@/modules/trips/components/TripCover';
import { tripStatus } from '@/modules/trips/components/tripStatus';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { useDebouncedValue } from '@/shared/hooks/useDebouncedValue';
import { destinationPhoto } from '@/modules/trips/components/coverFallback';
import { givenName, todayLabel, formatDateRange } from '@/shared/lib/format';
import { groupTrips, datesPassed } from '@/modules/trips/components/tripList';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import {
  TripCard,
  countdown,
  STATE_STYLE,
} from '@/modules/trips/components/TripCard';

import { QuickCreate } from './QuickCreate';

type HomeDashboardProps = { feed: HomeFeed; onOpenForm: () => void };

/** Trips per tab here; the rest are on the trips page. */
const SHOWN = 6;

const WRAP = 'mx-auto w-full max-w-[1320px] px-4 md:px-8';

function BigNumber({ unit, value }: { unit: string; value: number }) {
  const n = useCountUp(value);
  return (
    <span className='tnum'>
      {n}
      <span className='text-[0.45em] font-semibold text-white/80'>{unit}</span>
    </span>
  );
}

/** Trang của tôi once the user has trips (1page frame "Trang của tôi khi đã dùng"). */
export function HomeDashboard({ feed, onOpenForm }: HomeDashboardProps) {
  const user = useCurrentUser();
  const [tab, setTab] = useState<'ended' | 'active'>('active');
  const [q, setQ] = useState('');
  const keyword = useDebouncedValue(q.trim());
  // Same request as the page itself; the tab only picks from it.
  const trips = useTrips({ q: keyword || undefined });
  const groups = groupTrips(trips.data?.items ?? []);
  const inTab = tab === 'active' ? groups.open : groups.over;
  const [first, ...rest] = feed.tasks;
  const f = feed.featured;
  const cd = f && countdown(f);
  const photo = f && (f.coverUrl ?? destinationPhoto(f.name, f.id));
  const passed = !!f && datesPassed(f);

  return (
    <div className='pb-16'>
      {/* Hero: the trip that matters now, full width, photo in slow motion. */}
      <section className='relative isolate overflow-hidden bg-[#0B2A44] text-white'>
        {photo ? (
          <div className='absolute inset-0 -z-20 animate-ken-burns'>
            <TripCover name='' priority src={photo} sizes='100vw' />
          </div>
        ) : (
          <div className='absolute inset-0 -z-20 bg-[radial-gradient(120%_120%_at_10%_0%,#1FABEC_0%,#0B72B9_38%,#0B2A44_100%)]' />
        )}
        <div className='absolute inset-0 -z-10 bg-[#08223C]/72 md:bg-transparent md:bg-[linear-gradient(90deg,rgba(8,34,60,0.86)_0%,rgba(8,34,60,0.6)_38%,rgba(8,34,60,0.05)_80%)]' />

        <div
          className={cn(
            WRAP,
            'grid gap-8 pt-10 pb-20 lg:grid-cols-[1fr_400px] lg:items-end lg:pt-14 lg:pb-24'
          )}
        >
          <div className='min-w-0 animate-rise-in'>
            <p className='text-sm font-medium text-white/90'>
              Chào {givenName(user.fullName)} · {todayLabel()}
              {feed.tasks.length > 0 && (
                <> · {feed.tasks.length} việc đang chờ bạn</>
              )}
            </p>

            {f ? (
              <>
                <p className='mt-6 inline-flex items-center gap-2 rounded-full bg-white px-3 py-1 text-xs font-bold text-ink'>
                  {f.status === 'ongoing' ? (
                    <LiveDot className='bg-kinetic' />
                  ) : (
                    <span
                      className={cn(
                        'size-2 rounded-full',
                        STATE_STYLE[f.status].dot
                      )}
                    />
                  )}
                  {tripStatus(f).label.split(' · ')[0]}
                </p>
                <h1 className='mt-3 line-clamp-3 pb-1.5 text-[36px] leading-[1.08] font-bold tracking-[-0.03em] text-balance md:text-[52px]'>
                  {f.name}
                </h1>
                <div className='mt-5 flex flex-wrap items-end gap-x-8 gap-y-4'>
                  {cd && (
                    <p>
                      <span className='block text-sm font-semibold text-white/90'>
                        {cd.label}
                      </span>
                      <span className='text-[52px] leading-none font-bold tracking-[-0.03em] text-[#FDE68A]'>
                        <BigNumber unit={cd.unit} value={cd.value} />
                      </span>
                    </p>
                  )}
                  <div className='space-y-2 pb-1 text-sm text-white/85'>
                    <p className='flex flex-wrap items-center gap-2 font-semibold text-white'>
                      <CalendarIcon className='size-4' />
                      {formatDateRange(f.startDate, f.endDate)}
                      {passed && (
                        <Badge variant='warning'>Ngày đi đã qua</Badge>
                      )}
                    </p>
                    {f.firstStop && (
                      <p className='flex items-center gap-1.5'>
                        <MapPinIcon className='size-4' /> Điểm đầu tiên:{' '}
                        {f.firstStop}
                      </p>
                    )}
                    <div className='flex items-center gap-2'>
                      <AvatarStack max={5} size='sm' users={f.members} />
                      <span>{f.members.length} người</span>
                    </div>
                  </div>
                </div>
                {f.weatherNote && (
                  <p className='mt-5 inline-flex items-center gap-2 rounded-md bg-white/10 px-3 py-2 text-sm backdrop-blur'>
                    <CloudRainIcon className='size-4 shrink-0' />{' '}
                    {f.weatherNote}
                  </p>
                )}
                <div className='mt-6 flex flex-wrap gap-3'>
                  {f.status === 'ongoing' ? (
                    <Button asChild size='lg' variant='kinetic'>
                      <Link href={ROUTES.TRIPS.LIVE(f.id)}>
                        Theo dõi chuyến đi <ArrowRightIcon />
                      </Link>
                    </Button>
                  ) : (
                    <Button
                      asChild
                      size='lg'
                      className='bg-white text-ink hover:bg-white/90'
                    >
                      <Link href={ROUTES.TRIPS.DETAIL(f.id)}>
                        Mở chuyến đi <ArrowRightIcon />
                      </Link>
                    </Button>
                  )}
                  {passed && f.myRole !== 'member' && (
                    <Button
                      asChild
                      size='lg'
                      variant='outline'
                      className='border-white/60 bg-transparent text-white hover:bg-white/10'
                    >
                      <Link href={ROUTES.TRIPS.TAB(f.id, 'info')}>
                        Đổi ngày
                      </Link>
                    </Button>
                  )}
                  {f.status === 'ongoing' && (
                    <Button
                      asChild
                      size='lg'
                      variant='outline'
                      className='border-white/40 bg-transparent text-white hover:bg-white/10'
                    >
                      <Link href={ROUTES.TRIPS.DETAIL(f.id)}>Mở chuyến đi</Link>
                    </Button>
                  )}
                </div>
              </>
            ) : (
              <h1 className='mt-4 text-[44px] leading-[1.05] font-bold tracking-[-0.03em] md:text-[56px]'>
                Chuyến đi tiếp theo
                <br />
                của nhóm bạn là gì?
              </h1>
            )}
          </div>

          {first && (
            <div className='animate-rise-in rounded-xl bg-card p-5 text-foreground shadow-panel [animation-delay:150ms]'>
              <div className='flex items-start gap-3'>
                <span className='grid size-11 shrink-0 place-items-center rounded-lg bg-kinetic-tint text-kinetic-text'>
                  {first.kind === 'invitation' ? (
                    <MailOpenIcon className='size-5' />
                  ) : (
                    <ClipboardCheckIcon className='size-5' />
                  )}
                </span>
                <div className='min-w-0 flex-1'>
                  <p className='text-sm font-semibold text-kinetic-text'>
                    Việc tiếp theo
                  </p>
                  <h2 className='line-clamp-3 text-lg leading-snug font-bold'>
                    {first.title}
                  </h2>
                  {first.description && (
                    <p className='mt-1 text-sm text-muted-foreground'>
                      {first.description}
                    </p>
                  )}
                </div>
              </div>
              <Button asChild size='lg' className='mt-4 w-full'>
                <Link href={first.link}>{first.ctaLabel}</Link>
              </Button>
              {rest[0] && (
                <Link
                  href={rest[0].link}
                  className='mt-1 -mb-2 flex min-h-11 items-center justify-center rounded-sm text-center text-sm text-muted-foreground outline-none hover:text-foreground hover:underline focus-visible:ring-2 focus-visible:ring-primary'
                >
                  Việc sau:{' '}
                  {rest[0].title.charAt(0).toLowerCase() +
                    rest[0].title.slice(1)}
                </Link>
              )}
            </div>
          )}
        </div>
      </section>

      {/* Quick create overlaps the hero. */}
      <div className={cn(WRAP, '-mt-9')}>
        <div
          data-tour='hero'
          className='relative rounded-xl bg-card p-3 shadow-panel'
        >
          <QuickCreate
            compact
            onOpenForm={onOpenForm}
            suggestions={feed.ideaSuggestions}
          />
        </div>
      </div>

      {/* Trips */}
      <section className={cn(WRAP, 'mt-12')}>
        <div className='mb-5 flex flex-wrap items-center justify-between gap-3'>
          <h2 className='text-[28px] font-bold tracking-[-0.02em]'>
            Chuyến đi của bạn
          </h2>
          <div className='flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center'>
            <div className='relative'>
              <SearchIcon className='absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle-foreground' />
              <input
                value={q}
                aria-label='Tìm chuyến đi'
                placeholder='Tìm chuyến đi'
                onChange={e => setQ(e.target.value)}
                className='h-11 w-full rounded-md border border-input bg-card pr-3 pl-9 text-base outline-none placeholder:text-subtle-foreground focus-visible:border-primary focus-visible:ring-1 focus-visible:ring-primary sm:w-56 sm:text-sm'
              />
            </div>
            <ToggleGroup
              value={tab}
              type='single'
              aria-label='Lọc chuyến đi'
              onValueChange={v => v && setTab(v as 'ended' | 'active')}
              className='w-full rounded-md bg-primary-tint p-0.5 sm:w-fit'
            >
              {(
                [
                  ['active', 'Sắp tới', groups.open.length],
                  ['ended', 'Đã kết thúc', groups.over.length],
                ] as const
              ).map(([value, label, count]) => (
                <ToggleGroupItem
                  key={value}
                  value={value}
                  className='h-10 flex-1 rounded-md! px-4 sm:flex-none text-sm text-primary-hover hover:bg-card/60 hover:text-primary-hover focus-visible:ring-2 focus-visible:ring-primary data-[state=on]:bg-card data-[state=on]:font-bold data-[state=on]:text-primary data-[state=on]:shadow-card!'
                >
                  {label}
                  {trips.data && <span className='tnum text-xs'>{count}</span>}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          </div>
        </div>

        {trips.isPending ? (
          <div className='grid gap-5 sm:grid-cols-2 xl:grid-cols-3'>
            {[0, 1, 2].map(i => (
              <Skeleton key={i} className='h-80 rounded-xl' />
            ))}
          </div>
        ) : trips.isError ? (
          <EmptyState
            title='Chưa tải được chuyến đi'
            action={
              <Button variant='outline' onClick={() => trips.refetch()}>
                Tải lại
              </Button>
            }
          />
        ) : inTab.length === 0 ? (
          <EmptyState
            description={q ? 'Thử từ khóa khác.' : undefined}
            title={
              q
                ? 'Không có chuyến đi nào khớp'
                : tab === 'ended'
                  ? 'Chưa có chuyến đi nào kết thúc'
                  : 'Chưa có chuyến đi nào'
            }
          />
        ) : (
          <>
            {tab === 'active' ? (
              <ul className='grid gap-5 sm:grid-cols-2 xl:grid-cols-3'>
                {inTab.slice(0, SHOWN).map(t => (
                  <li key={t.id}>
                    <TripCard trip={t} />
                  </li>
                ))}
              </ul>
            ) : (
              <ul className='divide-y overflow-hidden rounded-xl border bg-card'>
                {inTab.slice(0, SHOWN).map(t => (
                  <li key={t.id}>
                    <TripRow trip={t} />
                  </li>
                ))}
              </ul>
            )}
            {inTab.length > SHOWN && (
              <Button asChild size='lg' className='mt-5' variant='outline'>
                <Link href={ROUTES.TRIPS.LIST}>
                  Xem tất cả chuyến đi <ArrowRightIcon />
                </Link>
              </Button>
            )}
          </>
        )}
      </section>

      {/* Destinations: a light brand band, scrolling sideways. */}
      <section className='mt-16 bg-[linear-gradient(180deg,#FFEFD9_0%,#F8FAFC_100%)] py-12'>
        <div className={WRAP}>
          <div className='mb-5 flex items-end justify-between gap-3'>
            <h2 className='text-[28px] leading-tight font-bold tracking-[-0.02em]'>
              Đang vào mùa đẹp
            </h2>
            <Link
              href={ROUTES.EXPLORE}
              className='flex min-h-11 shrink-0 items-center gap-1 rounded-sm text-sm font-bold text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-primary'
            >
              Khám phá <ArrowRightIcon className='size-4' />
            </Link>
          </div>
          <ul className='-mx-4 flex snap-x gap-4 overflow-x-auto px-4 pb-2 [scrollbar-width:none] md:mx-0 md:grid md:grid-cols-4 md:overflow-visible md:px-0'>
            {feed.nearby.map(p => (
              <li
                key={p.id}
                className='w-60 shrink-0 snap-start scroll-ml-4 md:w-auto'
              >
                <Link
                  href={ROUTES.EXPLORE}
                  className='hover-lift group relative block aspect-[3/4] overflow-hidden rounded-xl bg-ink shadow-card outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2'
                >
                  <Image
                    fill
                    alt={p.name}
                    src={p.imageUrl}
                    className='lift-zoom object-cover'
                    sizes='(min-width: 768px) 25vw, 240px'
                  />
                  <span className='absolute inset-0 bg-[linear-gradient(180deg,transparent_50%,rgba(8,22,40,0.82)_100%)]' />
                  <span className='absolute inset-x-4 bottom-4 text-white'>
                    <span className='block text-2xl font-bold tracking-[-0.02em]'>
                      {p.name}
                    </span>
                    <span className='text-sm text-white/85'>{p.note}</span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </div>
      </section>
    </div>
  );
}
