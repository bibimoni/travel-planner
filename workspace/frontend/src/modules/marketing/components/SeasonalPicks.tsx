'use client';

import { useSyncExternalStore } from 'react';

import Link from 'next/link';
import { ArrowRightIcon, CalendarDaysIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import {
  ContentCard,
  ContentCardSkeleton,
} from '@/shared/components/ContentCard';

import { pickSeasonal, type SeasonalPick } from '../data/seasonalDestinations';

/**
 * Current month (1–12), kept in sync with the clock: re-checked every hour
 * and whenever the tab becomes visible again, so a page left open across a
 * month boundary updates itself. `null` on the server (the landing page is
 * prerendered at build time, so the build's month would be wrong).
 */
const subscribe = (onChange: () => void) => {
  const timer = setInterval(onChange, 60 * 60 * 1000);
  document.addEventListener('visibilitychange', onChange);
  return () => {
    clearInterval(timer);
    document.removeEventListener('visibilitychange', onChange);
  };
};
const useCurrentMonth = () =>
  useSyncExternalStore(
    subscribe,
    () => new Date().getMonth() + 1,
    () => null
  );

const planHref = `${ROUTES.AUTH.SIGNUP}?next=${encodeURIComponent(ROUTES.DASHBOARD)}`;

const rememberIdea = (pick: SeasonalPick) =>
  sessionStorage.setItem('harmotrek.idea', `đi ${pick.destination.name}`);

function FeaturedCard({ pick, index }: { index: number; pick: SeasonalPick }) {
  const { season, rangeLabel, destination } = pick;
  return (
    <Reveal index={index}>
      <ContentCard
        size='lg'
        interactive
        layout='overlay'
        className='h-full'
        title={destination.name}
        image={destination.image}
        subtitle={season.highlight}
        eyebrow={destination.region}
        imageAlt={destination.imageAlt}
        note={
          <>
            <CalendarDaysIcon /> {rangeLabel}
          </>
        }
        badge={
          <Badge size='lg' variant='kinetic'>
            <span className='size-1.5 rounded-full bg-white' /> Đang vào mùa
          </Badge>
        }
        actions={
          <Button asChild size='sm' variant='outline' className='border-white'>
            <Link href={planHref} onClick={() => rememberIdea(pick)}>
              Lên kế hoạch <ArrowRightIcon />
            </Link>
          </Button>
        }
      />
    </Reveal>
  );
}

function UpcomingCard({ pick, index }: { index: number; pick: SeasonalPick }) {
  const { season, monthsAway, destination } = pick;
  return (
    <Reveal index={index}>
      <ContentCard
        interactive
        className='h-full'
        layout='horizontal'
        title={destination.name}
        image={destination.image}
        subtitle={season.highlight}
        imageAlt={destination.imageAlt}
        eyebrow={`${monthsAway === 1 ? 'Vào mùa từ tháng sau' : `Vào mùa sau ${monthsAway} tháng`} · ${pick.rangeLabel}`}
      />
    </Reveal>
  );
}

/**
 * "Tháng này nên đi đâu?": destinations at their best right now, picked from
 * the visitor's current month, plus those coming into season soon.
 */
export function SeasonalPicks() {
  const month = useCurrentMonth();

  return (
    <section id='mua-nay' className='border-y bg-secondary py-20 md:py-24'>
      <div className='container-app'>
        <Reveal className='mb-8 flex flex-col justify-between gap-4 md:flex-row md:items-end'>
          <div>
            <p className='mb-2 text-sm font-bold tracking-[0.04em] text-kinetic-text uppercase'>
              Gợi ý theo mùa
            </p>
            <h2 className='text-[32px] leading-[1.05] font-bold tracking-[-0.035em] md:text-[44px]'>
              {month ? `Tháng ${month} nên đi đâu?` : 'Mùa này nên đi đâu?'}
            </h2>
          </div>
          <p className='max-w-md text-muted-foreground'>
            Mỗi nơi có một thời điểm đẹp nhất trong năm. Đây là những điểm đến
            đang vào mùa, rủ cả nhóm lên kế hoạch ngay để không lỡ dịp.
          </p>
        </Reveal>

        {month === null ? (
          <div className='grid gap-4 md:grid-cols-2'>
            <ContentCardSkeleton size='lg' layout='overlay' />
            <ContentCardSkeleton size='lg' layout='overlay' />
          </div>
        ) : (
          <SeasonalGrid month={month} />
        )}
      </div>
    </section>
  );
}

function SeasonalGrid({ month }: { month: number }) {
  const { now, soon } = pickSeasonal(month);
  // Always show something: if nothing is in season, promote the nearest ones.
  const featured = now.length ? now : soon.slice(0, 2);
  const upcoming = now.length ? soon : soon.slice(2);

  return (
    <>
      <div
        className={cn(
          'grid gap-4',
          featured.length > 1 && 'md:grid-cols-2',
          // 3, 5, 6… fit a 3-column row; 2 and 4 stay 2 columns (no gaps).
          featured.length > 2 && featured.length !== 4 && 'lg:grid-cols-3'
        )}
      >
        {featured.map((pick, i) => (
          <FeaturedCard index={i} pick={pick} key={pick.destination.id} />
        ))}
      </div>
      {upcoming.length > 0 && (
        <>
          <h3 className='mt-10 mb-4 text-lg font-bold'>Sắp vào mùa</h3>
          <div className='grid gap-4 sm:grid-cols-2 lg:grid-cols-3'>
            {upcoming.map((pick, i) => (
              <UpcomingCard index={i} pick={pick} key={pick.destination.id} />
            ))}
          </div>
        </>
      )}
    </>
  );
}
