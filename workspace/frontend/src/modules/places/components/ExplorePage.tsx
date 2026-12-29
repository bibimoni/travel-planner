'use client';

import type { PlaceCategory } from '@/modules/places/types';

import { useState } from 'react';

import Link from 'next/link';
import { useRouter, usePathname, useSearchParams } from 'next/navigation';
import {
  PlusIcon,
  SearchIcon,
  ArrowLeftIcon,
  MapPinnedIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { formatVnd } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { isGinTripId } from '@/modules/trips/tripId';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';
import { LoadMore } from '@/shared/components/LoadMore';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { ChoiceChip } from '@/shared/components/ChoiceChip';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { ContentCard } from '@/shared/components/ContentCard';
import { useTrip } from '@/modules/trips/services/trips.query';
import { useInfinitePlaces } from '@/modules/places/services/places.query';
import { CATEGORY_COLOR, CATEGORY_LABEL } from '@/modules/places/constants';
import { useProposalPages } from '@/modules/community/services/community.query';
import { useMyDeclaration } from '@/modules/declarations/services/declarations.query';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';

import { PlaceDetail } from './PlaceDetail';
import { GinExplorePage } from './GinExplorePage';

const CATEGORIES = Object.keys(CATEGORY_LABEL) as PlaceCategory[];
const DISTANCES = [
  ['500', '≤ 500 m'],
  ['1000', '≤ 1 km'],
  ['2000', '≤ 2 km'],
] as const;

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

function DemoExplorePage() {
  const sp = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();
  const tripId = sp.get('trip') ?? undefined;
  // /explore/:placeId is "Chi tiết địa điểm" (sitemap); ?trip= is kept.
  const selected = pathname.split('/')[2] || null;
  const qs = sp.toString() ? `?${sp.toString()}` : '';
  const setSelected = (id: null | string) =>
    router.push(`${ROUTES.EXPLORE}${id ? `/${id}` : ''}${qs}`, {
      scroll: false,
    });
  const trip = useTrip(tripId ?? '');
  const mine = useMyDeclaration(tripId ?? '');
  const wide = useMediaQuery('(min-width: 1280px)');
  // UC-09-0001 lives in its own pages (/explore/proposals…), linked from here.
  const proposalTotal = useProposalPages().data?.pages[0]?.meta.total ?? 0;
  const needsInfo =
    useProposalPages('needs_info').data?.pages[0]?.meta.total ?? 0;

  const [q, setQ] = useState('');
  const [openNow, setOpenNow] = useState(false);
  const [distance, setDistance] = useState('');
  const [categories, setCategories] = useState<PlaceCategory[]>([]);

  const places = useInfinitePlaces({
    q,
    openNow,
    categories,
    maxDistance: distance ? Number(distance) : undefined,
  });
  const list = places.data?.pages.flatMap(p => p.items) ?? [];
  const total = places.data?.pages[0]?.meta.total ?? 0;
  const chosen = new Map(mine.data?.places.map(p => [p.placeId, p.priority]));
  const readOnly =
    !!trip.data && (trip.data.archived || trip.data.status === 'ended');

  const toggleCat = (c: PlaceCategory) =>
    setCategories(cs =>
      cs.includes(c) ? cs.filter(x => x !== c) : [...cs, c]
    );

  // Below xl the detail is its own page (no side panel).
  if (!wide && selected) {
    return (
      <div className='mx-auto w-full max-w-2xl pb-16'>
        <button
          type='button'
          onClick={() => setSelected(null)}
          className='flex items-center gap-1.5 px-4 py-3 text-sm font-bold text-primary'
        >
          <ArrowLeftIcon className='size-4' /> Khám phá
        </button>
        <div className='overflow-hidden bg-card sm:rounded-xl sm:shadow-card'>
          <PlaceDetail tripId={tripId} placeId={selected} readOnly={readOnly} />
        </div>
      </div>
    );
  }

  return (
    <div className='flex h-[calc(100dvh-61px)] min-h-0 flex-col'>
      {tripId && trip.data && (
        <div className='flex flex-wrap items-center gap-3 border-b bg-primary-tint-soft px-4 py-2 text-sm'>
          <Link
            href={ROUTES.TRIPS.TAB(tripId, 'map')}
            className='flex items-center gap-1.5 font-bold text-primary hover:underline'
          >
            <ArrowLeftIcon className='size-4' /> {trip.data.name}
          </Link>
          <span className='text-muted-foreground'>
            Đang chọn địa điểm cho chuyến đi này. Việc chọn chỉ dành cho bạn.
          </span>
        </div>
      )}

      {/* Brand band (DESIGN.md update 2026-11-26): title + search. */}
      <div className='relative isolate flex flex-wrap items-center gap-x-6 gap-y-3 overflow-hidden bg-[#0B2A44] px-4 py-5 text-white md:px-6'>
        <div className='absolute inset-0 -z-10 bg-[radial-gradient(120%_200%_at_0%_0%,#1FABEC_0%,#0B72B9_45%,#0B2A44_100%)]' />
        <div
          aria-hidden
          className='absolute -top-20 right-10 -z-10 size-56 rounded-full border-[20px] border-white/6'
        />
        <div className='animate-rise-in'>
          <h1 className='text-2xl font-bold tracking-[-0.02em] md:text-[28px]'>
            Khám phá
          </h1>
          <p className='text-sm text-white/80'>
            Địa điểm có giờ mở cửa, chi phí và nguồn dữ liệu rõ ràng
          </p>
        </div>
        <div className='relative w-full sm:ml-auto sm:w-96'>
          <SearchIcon className='absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-subtle-foreground' />
          <input
            value={q}
            aria-label='Tìm địa điểm'
            onChange={e => setQ(e.target.value)}
            placeholder='Tìm đền, quán phở, cà phê…'
            className='h-11 w-full rounded-full border-0 bg-white pr-4 pl-10 text-sm text-foreground shadow-panel outline-none focus-visible:ring-2 focus-visible:ring-brand'
          />
        </div>
        <div className='flex w-full flex-wrap items-center gap-2 sm:w-auto'>
          {proposalTotal > 0 && (
            <Link
              href={ROUTES.PROPOSALS}
              className='flex h-11 items-center gap-2 rounded-full bg-white/12 px-4 text-sm font-semibold ring-1 ring-white/25 backdrop-blur transition-colors hover:bg-white/20'
            >
              <MapPinnedIcon className='size-4' />
              Đề xuất của bạn · {proposalTotal}
              {needsInfo > 0 && (
                <span className='rounded-full bg-kinetic px-2 py-0.5 text-[11px] font-bold text-white'>
                  {needsInfo} cần bổ sung
                </span>
              )}
            </Link>
          )}
          <Link
            href={ROUTES.PROPOSAL_NEW}
            className='flex h-11 items-center gap-1.5 rounded-full bg-kinetic px-4 text-sm font-bold text-white shadow-panel transition-colors hover:bg-kinetic-hover'
          >
            <PlusIcon className='size-4' /> Đề xuất địa điểm mới
          </Link>
        </div>
      </div>

      <div className='flex flex-wrap items-center gap-2 border-b bg-card px-4 py-3'>
        <div className='flex flex-wrap gap-2'>
          {CATEGORIES.map(c => (
            <ChoiceChip
              key={c}
              onToggle={() => toggleCat(c)}
              className='h-9 px-3 text-[13px]'
              selected={categories.includes(c)}
            >
              <span
                aria-hidden
                className='size-2 rounded-full'
                style={{ background: CATEGORY_COLOR[c] }}
              />
              {CATEGORY_LABEL[c]}
            </ChoiceChip>
          ))}
          <ChoiceChip
            selected={openNow}
            className='h-9 px-3 text-[13px]'
            onToggle={() => setOpenNow(v => !v)}
          >
            Đang mở cửa
          </ChoiceChip>
        </div>
        <ToggleGroup
          type='single'
          value={distance}
          onValueChange={setDistance}
          className='rounded-md bg-secondary p-0.5'
        >
          {DISTANCES.map(([v, l]) => (
            <ToggleGroupItem key={v} value={v} className='h-8 px-2.5 text-xs'>
              {l}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <span className='tnum ml-auto text-sm text-muted-foreground'>
          {list.length < total ? `${list.length}/${total}` : total} địa điểm
        </span>
      </div>

      <div className='grid min-h-0 flex-1 xl:grid-cols-[380px_1fr_420px] lg:grid-cols-[380px_1fr]'>
        <ul
          aria-label='Danh sách địa điểm'
          className='min-h-0 space-y-3 overflow-y-auto border-r bg-background p-3'
        >
          {places.isPending ? (
            [0, 1, 2, 3].map(i => <Skeleton key={i} className='h-24' />)
          ) : places.isError ? (
            <EmptyState
              title='Chưa tải được địa điểm'
              action={
                <Button variant='outline' onClick={() => places.refetch()}>
                  Tải lại
                </Button>
              }
            />
          ) : list.length === 0 ? (
            <EmptyState
              title='Không có địa điểm nào khớp'
              description='Thử bỏ bớt bộ lọc hoặc tìm từ khóa khác.'
            />
          ) : (
            list.map(p => (
              <li key={p.id}>
                <button
                  type='button'
                  aria-pressed={selected === p.id}
                  onClick={() => setSelected(p.id)}
                  className='block w-full text-left'
                >
                  <ContentCard
                    size='sm'
                    interactive
                    title={p.name}
                    imageAlt={p.name}
                    subtitleLines={1}
                    image={p.imageUrl}
                    layout='horizontal'
                    className={cn(selected === p.id && 'border-primary')}
                    note={`~${p.visitMinutes} phút · ${p.cost ? formatVnd(p.cost) : 'Miễn phí'} · ${p.distanceM} m`}
                    aside={
                      chosen.has(p.id) ? (
                        <Badge size='sm' variant='tint'>
                          {chosen.get(p.id) === 'required'
                            ? 'Bắt buộc'
                            : 'Ưu tiên'}
                        </Badge>
                      ) : undefined
                    }
                    subtitle={
                      <span
                        className={
                          p.openNow
                            ? 'font-semibold text-primary'
                            : 'font-semibold text-kinetic-text'
                        }
                      >
                        {p.openLabel}
                      </span>
                    }
                    eyebrow={
                      <span className='flex items-center gap-2'>
                        {CATEGORY_LABEL[p.category]}
                        {p.discontinued && (
                          <Badge size='sm' variant='danger'>
                            Ngừng hoạt động
                          </Badge>
                        )}
                        {!p.verified && !p.discontinued && (
                          <Badge size='sm' variant='warning'>
                            Chưa xác minh
                          </Badge>
                        )}
                      </span>
                    }
                  />
                </button>
              </li>
            ))
          )}
          {list.length > 0 && (
            <li>
              <LoadMore
                hasMore={!!places.hasNextPage}
                remaining={total - list.length}
                doneLabel='Đã hiện hết địa điểm.'
                loading={places.isFetchingNextPage}
                onLoad={() => places.fetchNextPage()}
              />
            </li>
          )}
        </ul>

        <div className='relative hidden min-h-0 lg:block'>
          <RouteMap
            drawn
            onPin={setSelected}
            activePin={selected}
            className='absolute inset-0'
            pins={list.map(p => ({
              id: p.id,
              label: p.name,
              x: (p.mapX / 100) * 320,
              y: (p.mapY / 100) * 240,
              color: CATEGORY_COLOR[p.category],
            }))}
          />
          <p className='absolute bottom-3 left-3 rounded-md bg-card px-2.5 py-1 text-xs text-muted-foreground shadow-card'>
            Bản đồ minh họa khu Hồ Hoàn Kiếm · Phố đi bộ (tối T6–CN)
          </p>
        </div>

        <aside className='hidden min-h-0 overflow-y-auto border-l bg-card xl:block'>
          {selected ? (
            <PlaceDetail
              tripId={tripId}
              placeId={selected}
              readOnly={readOnly}
            />
          ) : (
            <p className='p-6 text-center text-sm text-muted-foreground'>
              Chọn một địa điểm để xem chi tiết.
            </p>
          )}
        </aside>
      </div>
    </div>
  );
}
