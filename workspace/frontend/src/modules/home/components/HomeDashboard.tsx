'use client';

import type { HomeFeed } from '@/modules/home/types';

import { useState } from 'react';

import Link from 'next/link';
import { SearchIcon, ClipboardCheckIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { stripRefs } from '@/shared/components/RichText';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { ContentCard } from '@/shared/components/ContentCard';
import { useTrips } from '@/modules/trips/services/trips.query';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { givenName, todayLabel, formatDateRange } from '@/shared/lib/format';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import {
  tripStatus,
  declarationLine,
} from '@/modules/trips/components/tripStatus';

import { QuickCreate } from './QuickCreate';

type HomeDashboardProps = { feed: HomeFeed; onOpenForm: () => void };

/** Trang của tôi once the user has trips (frames home, home-bell). */
export function HomeDashboard({ feed, onOpenForm }: HomeDashboardProps) {
  const user = useCurrentUser();
  const [tab, setTab] = useState<'ended' | 'active'>('active');
  const [q, setQ] = useState('');
  const trips = useTrips({ status: tab, q: q.trim() || undefined });
  const [first, ...rest] = feed.tasks;

  return (
    <div className='container-app py-8'>
      <div className='mb-6 flex flex-wrap items-baseline gap-x-4'>
        <h1 className='text-[34px] font-bold tracking-[-0.03em]'>
          Chào {givenName(user.fullName)}
        </h1>
        <p className='text-sm text-muted-foreground'>
          {todayLabel()}
          {feed.tasks.length > 0 && (
            <>
              {' '}
              ·{' '}
              <strong className='text-foreground'>
                {feed.tasks.length} việc đang chờ bạn
              </strong>
            </>
          )}
        </p>
      </div>

      <div className='grid gap-8 lg:grid-cols-[1fr_320px]'>
        <div className='min-w-0 space-y-8'>
          {first && (
            <Reveal>
              <div className='flex items-start gap-4 rounded-lg border bg-card p-5 shadow-card'>
                <div className='min-w-0 flex-1'>
                  <p className='mb-1 flex items-center gap-2 text-xs font-bold tracking-[0.05em] text-kinetic-text uppercase'>
                    <span className='size-2 rounded-full bg-kinetic' /> Việc
                    tiếp theo
                  </p>
                  <h2 className='text-xl font-bold tracking-[-0.02em]'>
                    {first.title}
                  </h2>
                  {first.description && (
                    <p className='mt-1 text-muted-foreground'>
                      {first.description}
                    </p>
                  )}
                  <div className='mt-4 flex flex-wrap items-center gap-4'>
                    <Button asChild size='lg'>
                      <Link href={first.link}>{first.ctaLabel}</Link>
                    </Button>
                    {rest[0] && (
                      <Link
                        href={rest[0].link}
                        className='text-sm text-muted-foreground hover:text-primary hover:underline'
                      >
                        Việc sau:{' '}
                        {rest[0].title.charAt(0).toLowerCase() +
                          rest[0].title.slice(1)}
                      </Link>
                    )}
                  </div>
                </div>
                <span className='hidden size-12 shrink-0 place-items-center rounded-lg bg-warning-tint text-warning-text sm:grid'>
                  <ClipboardCheckIcon className='size-6' />
                </span>
              </div>
            </Reveal>
          )}

          <div data-tour='hero'>
            <QuickCreate
              compact
              onOpenForm={onOpenForm}
              suggestions={feed.ideaSuggestions}
            />
          </div>

          {feed.featured && (
            <Reveal>
              <ContentCard
                size='lg'
                interactive
                layout='horizontal'
                title={feed.featured.name}
                imageAlt={feed.featured.name}
                image={feed.featured.coverUrl}
                subtitle={feed.featured.weatherNote}
                href={ROUTES.TRIPS.DETAIL(feed.featured.id)}
                eyebrow={`Chuyến đi · ${tripStatus(feed.featured).label.split(' · ')[0]}`}
                className='[&>div:first-child]:aspect-[4/3] [&>div:first-child]:w-44 sm:[&>div:first-child]:w-72'
                note={
                  <>
                    {formatDateRange(
                      feed.featured.startDate,
                      feed.featured.endDate
                    )}
                    {feed.featured.firstStop && (
                      <> · Điểm đầu tiên: {feed.featured.firstStop}</>
                    )}
                    {' · '}
                    {feed.featured.members.length} người
                  </>
                }
              />
            </Reveal>
          )}

          <section>
            <div className='mb-4 flex flex-wrap items-center justify-between gap-3'>
              <h2 className='text-2xl font-bold tracking-[-0.02em]'>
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
              <div className='grid gap-5 sm:grid-cols-2'>
                <Skeleton className='h-64' />
                <Skeleton className='h-64' />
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
              <div className='grid gap-5 sm:grid-cols-2'>
                {trips.data.items.map((t, i) => {
                  const status = tripStatus(t);
                  const line = declarationLine(t);
                  return (
                    <Reveal key={t.id} index={i % 2}>
                      <ContentCard
                        interactive
                        title={t.name}
                        imageAlt={t.name}
                        subtitleLines={1}
                        className='h-full'
                        image={t.coverUrl}
                        eyebrow={status.label}
                        href={ROUTES.TRIPS.DETAIL(t.id)}
                        subtitle={
                          t.lastMessage
                            ? `${t.lastMessage.authorName}: ${stripRefs(t.lastMessage.text)}`
                            : undefined
                        }
                        note={
                          line ??
                          (t.startDate
                            ? formatDateRange(t.startDate, t.endDate)
                            : undefined)
                        }
                        badge={
                          t.hasUnread ? (
                            <Badge size='sm' variant='kinetic'>
                              Tin mới
                            </Badge>
                          ) : undefined
                        }
                      />
                    </Reveal>
                  );
                })}
              </div>
            )}
          </section>
        </div>

        <aside className='space-y-5'>
          <div>
            <div className='mb-3 flex items-baseline justify-between'>
              <h2 className='text-lg font-bold tracking-[-0.01em]'>
                Tối nay quanh Hồ Gươm
              </h2>
              <Link
                href={ROUTES.EXPLORE}
                className='text-sm font-bold text-primary hover:underline'
              >
                Xem bản đồ
              </Link>
            </div>
            <div className='grid grid-cols-2 gap-3'>
              {feed.nearby.map(p => (
                <ContentCard
                  size='sm'
                  key={p.id}
                  interactive
                  title={p.name}
                  layout='overlay'
                  imageAlt={p.name}
                  subtitle={p.note}
                  subtitleLines={1}
                  image={p.imageUrl}
                  className='min-h-[150px]'
                />
              ))}
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}
