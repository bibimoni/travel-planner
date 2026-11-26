'use client';

import type { HomeFeed } from '@/modules/home/types';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import {
  MapPinIcon,
  SearchIcon,
  CloudRainIcon,
  ArrowRightIcon,
  ClipboardCheckIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { LiveDot } from '@/shared/components/LiveDot';
import { Button } from '@/shared/components/ui/button';
import { useCountUp } from '@/shared/hooks/useCountUp';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { useTrips } from '@/modules/trips/services/trips.query';
import { TripCover } from '@/modules/trips/components/TripCover';
import { tripStatus } from '@/modules/trips/components/tripStatus';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { givenName, todayLabel, formatDateRange } from '@/shared/lib/format';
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
  const trips = useTrips({ status: tab, q: q.trim() || undefined });
  const [first, ...rest] = feed.tasks;
  const f = feed.featured;
  const cd = f && countdown(f);

  return (
    <div className='pb-16'>
      {/* Hero: the trip that matters now, full width, photo in slow motion. */}
      <section className='relative isolate overflow-hidden bg-[#0B2A44] text-white'>
        {f?.coverUrl ? (
          <div className='absolute inset-0 -z-20 animate-ken-burns'>
            <TripCover priority name={f.name} sizes='100vw' src={f.coverUrl} />
          </div>
        ) : (
          <div className='absolute inset-0 -z-20 bg-[radial-gradient(120%_120%_at_10%_0%,#1FABEC_0%,#0B72B9_38%,#0B2A44_100%)]' />
        )}
        <div className='absolute inset-0 -z-10 bg-[linear-gradient(90deg,rgba(8,22,40,0.92)_0%,rgba(8,22,40,0.7)_45%,rgba(8,22,40,0.25)_100%)]' />

        <div
          className={cn(
            WRAP,
            'grid gap-8 pt-10 pb-20 lg:grid-cols-[1fr_400px] lg:items-end lg:pt-14 lg:pb-24'
          )}
        >
          <div className='min-w-0 animate-rise-in'>
            <p className='text-sm text-white/75'>
              Chào {givenName(user.fullName)} · {todayLabel()}
              {feed.tasks.length > 0 && (
                <> · {feed.tasks.length} việc đang chờ bạn</>
              )}
            </p>

            {f ? (
              <>
                <p className='mt-6 inline-flex items-center gap-2 rounded-full bg-white/12 px-3 py-1 text-xs font-bold tracking-wide uppercase backdrop-blur'>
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
                <h1 className='mt-3 text-[40px] leading-[1.05] font-bold tracking-[-0.03em] md:text-[56px]'>
                  {f.name}
                </h1>
                <div className='mt-5 flex flex-wrap items-end gap-x-8 gap-y-4'>
                  {cd && (
                    <p>
                      <span className='block text-xs font-semibold tracking-wide text-white/70 uppercase'>
                        {cd.label}
                      </span>
                      <span className='text-[56px] leading-none font-bold tracking-[-0.03em]'>
                        <BigNumber unit={cd.unit} value={cd.value} />
                      </span>
                    </p>
                  )}
                  <div className='space-y-2 pb-1 text-sm text-white/85'>
                    <p>{formatDateRange(f.startDate, f.endDate)}</p>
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

          {/* Next task as a glass card on the photo. */}
          {first && (
            <div className='animate-rise-in rounded-xl border border-white/20 bg-white/12 p-5 shadow-panel backdrop-blur-md [animation-delay:150ms]'>
              <p className='mb-2 flex items-center gap-2 text-xs font-bold tracking-[0.05em] uppercase'>
                <LiveDot className='bg-kinetic' /> Việc tiếp theo
              </p>
              <div className='flex items-start gap-3'>
                <div className='min-w-0 flex-1'>
                  <h2 className='text-lg leading-snug font-bold'>
                    {first.title}
                  </h2>
                  {first.description && (
                    <p className='mt-1 text-sm text-white/80'>
                      {first.description}
                    </p>
                  )}
                </div>
                <span className='grid size-10 shrink-0 place-items-center rounded-lg bg-white/15'>
                  <ClipboardCheckIcon className='size-5' />
                </span>
              </div>
              <Button
                asChild
                className='mt-4 w-full bg-white text-ink hover:bg-white/90'
              >
                <Link href={first.link}>{first.ctaLabel}</Link>
              </Button>
              {rest[0] && (
                <Link
                  href={rest[0].link}
                  className='mt-3 block text-center text-sm text-white/75 hover:text-white hover:underline'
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
          <div className='flex items-center gap-2'>
            <div className='relative'>
              <SearchIcon className='absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-subtle-foreground' />
              <input
                value={q}
                aria-label='Tìm chuyến đi'
                placeholder='Tìm chuyến đi'
                onChange={e => setQ(e.target.value)}
                className='h-9 w-40 rounded-md border border-input bg-card pr-3 pl-8 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand sm:w-48'
              />
            </div>
            <ToggleGroup
              value={tab}
              type='single'
              className='rounded-md bg-secondary p-0.5'
              onValueChange={v => v && setTab(v as 'ended' | 'active')}
            >
              <ToggleGroupItem value='active' className='h-8 px-3 text-sm'>
                Sắp tới
              </ToggleGroupItem>
              <ToggleGroupItem value='ended' className='h-8 px-3 text-sm'>
                Đã kết thúc
              </ToggleGroupItem>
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
        ) : trips.data.items.length === 0 ? (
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
          <div className='grid gap-5 sm:grid-cols-2 xl:grid-cols-3'>
            {trips.data.items.map((t, i) => (
              <Reveal key={t.id} index={i % 3}>
                <TripCard trip={t} />
              </Reveal>
            ))}
          </div>
        )}
      </section>

      {/* Destinations: a light brand band, scrolling sideways. */}
      <section className='mt-16 bg-[linear-gradient(180deg,#EAF5FC_0%,#F8FAFC_100%)] py-12'>
        <div className={WRAP}>
          <div className='mb-5 flex items-end justify-between gap-3'>
            <div>
              <p className='text-xs font-bold tracking-[0.08em] text-primary uppercase'>
                Gợi ý cho chuyến tới
              </p>
              <h2 className='mt-1 text-[28px] font-bold tracking-[-0.02em]'>
                Đang vào mùa đẹp
              </h2>
            </div>
            <Link
              href={ROUTES.EXPLORE}
              className='flex items-center gap-1 text-sm font-bold text-primary hover:underline'
            >
              Khám phá <ArrowRightIcon className='size-4' />
            </Link>
          </div>
          <ul className='-mx-4 flex snap-x gap-4 overflow-x-auto px-4 pb-2 [scrollbar-width:none] md:mx-0 md:grid md:grid-cols-4 md:overflow-visible md:px-0'>
            {feed.nearby.map((p, i) => (
              <Reveal
                as='li'
                index={i}
                key={p.id}
                className='w-60 shrink-0 snap-start md:w-auto'
              >
                <Link
                  href={ROUTES.EXPLORE}
                  className='hover-lift group relative block aspect-[3/4] overflow-hidden rounded-xl bg-ink shadow-card'
                >
                  <Image
                    fill
                    alt={p.name}
                    src={p.imageUrl}
                    className='lift-zoom object-cover'
                    sizes='(min-width: 768px) 25vw, 240px'
                  />
                  <span className='absolute inset-0 bg-[linear-gradient(180deg,transparent_40%,rgba(8,22,40,0.85)_100%)]' />
                  <span className='absolute inset-x-4 bottom-4 text-white'>
                    <span className='block text-2xl font-bold tracking-[-0.02em]'>
                      {p.name}
                    </span>
                    <span className='text-sm text-white/85'>{p.note}</span>
                  </span>
                </Link>
              </Reveal>
            ))}
          </ul>
        </div>
      </section>
    </div>
  );
}
