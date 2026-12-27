'use client';

import type { ExploreFilter } from '../exploreFilter';

import { useRef, useMemo, useState, useEffect, useDeferredValue } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { toast } from 'sonner';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import {
  XIcon,
  MapIcon,
  ListIcon,
  PlusIcon,
  SearchIcon,
  ArrowLeftIcon,
  ExternalLinkIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { LoadMore } from '@/shared/components/LoadMore';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { useTrip } from '@/modules/trips/services/trips.query';
import { LazyLeafletMap } from '@/shared/components/LazyLeafletMap';
import { useMapPlaces } from '@/modules/assistant-mock/useMapPlaces';
import { destinationPhoto } from '@/modules/trips/components/coverFallback';
import {
  categoryLabel,
  durationLabel,
} from '@/modules/assistant-mock/planView';
import { ginDeclarationsApi } from '@/modules/declarations/services/declarations.gin';
import {
  declarationKeys,
  useMyDeclaration,
} from '@/modules/declarations/services/declarations.query';

import { CategoryMark } from './CategoryMark';
import { categoryStyle } from '../categoryStyle';
import { ExploreFilters } from './ExploreFilters';
import {
  matching,
  NO_FILTER,
  inCategory,
  inProvince,
  isFiltering,
  provincesOf,
} from '../exploreFilter';

const PRIORITY_LABEL = { preferred: 'Ưu tiên', required: 'Bắt buộc' };
type Priority = keyof typeof PRIORITY_LABEL;

const PAGE = 20;
// Same objects every render, so the map is not drawn again for nothing.
const NO_STOPS: never[] = [];
const noop = () => {};

const clock = (minute: number) =>
  `${String(Math.floor(minute / 60) % 24).padStart(2, '0')}:${String(minute % 60).padStart(2, '0')}`;

function Fact({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <div className='min-w-0'>
      <dt className='text-xs text-muted-foreground'>{label}</dt>
      <dd className='font-semibold'>{children}</dd>
    </div>
  );
}

/**
 * Khám phá over the places plans are really built from. One panel holds the
 * search, the filters and what they found; the map fills the rest and carries
 * the detail. On a phone the list and the map take turns.
 */
export function GinExplorePage({ tripId }: { tripId?: string }) {
  const places = useMapPlaces();
  const trip = useTrip(tripId ?? '');
  const mine = useMyDeclaration(tripId ?? '');
  const client = useQueryClient();
  const [filter, setFilter] = useState(NO_FILTER);
  const [shown, setShown] = useState(PAGE);
  const [selected, setSelected] = useState<null | string>(null);
  // Phones only: which of the two is on screen.
  const [view, setView] = useState<'map' | 'list'>('list');

  const chosen = useMemo(
    () => new Map(mine.data?.places.map(p => [p.placeId, p.priority])),
    [mine.data]
  );
  // Typing stays instant; the list and the map catch up right after.
  const applied = useDeferredValue(filter);
  const found = useMemo(
    () => matching(places.data ?? [], applied, chosen),
    [chosen, applied, places.data]
  );
  const counts = useMemo(() => {
    const by = new Map<string, number>();
    for (const p of places.data ?? []) if (!p.base) by.set(p.category ?? '', 0);
    for (const p of found)
      if (inProvince(p, applied.province))
        by.set(p.category ?? '', by.get(p.category ?? '')! + 1);
    return [...by].sort(([a], [b]) => a.localeCompare(b));
  }, [found, places.data, applied.province]);
  const allProvinces = useMemo(
    () => provincesOf(places.data ?? []),
    [places.data]
  );
  const provinces = useMemo(
    () =>
      allProvinces.map((name): [string, number] => [
        name,
        found.filter(
          p => inProvince(p, name) && inCategory(p, applied.category)
        ).length,
      ]),
    [found, allProvinces, applied.category]
  );
  const list = useMemo(
    () =>
      found.filter(
        p => inCategory(p, applied.category) && inProvince(p, applied.province)
      ),
    [found, applied.category, applied.province]
  );
  const dots = useMemo(
    () =>
      list.map(p => ({
        id: p.id,
        lat: p.lat,
        lon: p.lon,
        title: p.name,
        color: categoryStyle(p.category).color,
      })),
    [list]
  );
  // A place the filters hide is no longer on the map, so its card closes too.
  const place = list.find(p => p.id === selected);
  // No photo of that province: the plain dark header, never another city's.
  const photo =
    filter.province === null
      ? '/images/places/ho-hoan-kiem.jpg'
      : destinationPhoto(filter.province);
  const cardBeside = useMediaQuery('(min-width: 1280px)');
  const readOnly =
    !!trip.data && (trip.data.archived || trip.data.status === 'ended');

  // The choice lives in the caller's declaration, which the solver reads.
  const choose = useMutation({
    onError: e => toast.error(ApiError.from(e).message),
    onSuccess: () => {
      void client.invalidateQueries({
        queryKey: declarationKeys.mine(tripId!),
      });
    },
    mutationFn: async (priority: null | Priority) => {
      const current = await ginDeclarationsApi.mine(tripId!);
      const others = current.places.filter(p => p.placeId !== place!.id);
      return ginDeclarationsApi.save(
        tripId!,
        current.status === 'confirmed' ? 'confirmed' : 'draft',
        {
          ...current,
          places: priority
            ? [...others, { priority, name: place!.name, placeId: place!.id }]
            : others,
        }
      );
    },
  });

  const change = (next: Partial<ExploreFilter>) => {
    setFilter(f => ({ ...f, ...next }));
    setShown(PAGE);
  };
  const clear = () => change({ ...NO_FILTER, sort: filter.sort });

  // Picked on the map: bring its row into the list and into view.
  const index = place ? list.indexOf(place) : -1;
  const rows = Math.max(shown, index + 1);
  const rowOf = (id: string) => document.getElementById(`place-${id}`);
  const closed = useRef<null | string>(null);
  useEffect(() => {
    if (selected) rowOf(selected)?.scrollIntoView?.({ block: 'nearest' });
    else if (closed.current) rowOf(closed.current)?.focus();
    closed.current = null;
  }, [selected]);
  const close = () => {
    closed.current = selected;
    setSelected(null);
  };

  const detail = place && (
    <div className='space-y-3 p-4'>
      <div className='flex items-start gap-3'>
        <CategoryMark category={place.category} />
        <div className='min-w-0 flex-1'>
          <p className='text-sm text-muted-foreground'>
            {categoryLabel(place.category)}
          </p>
          <h2 className='text-xl leading-tight font-bold text-balance'>
            {place.name}
          </h2>
        </div>
        <Button
          size='icon-lg'
          variant='ghost'
          onClick={close}
          className='-mt-2 -mr-2'
          aria-label='Đóng chi tiết địa điểm'
        >
          <XIcon />
        </Button>
      </div>
      <dl className='grid grid-cols-2 gap-x-4 gap-y-3 text-sm'>
        {place.windows?.length ? (
          <Fact label='Mở cửa (ước tính)'>
            {place.windows
              .map(w => `${clock(w.openMinute)} – ${clock(w.closeMinute)}`)
              .join(', ')}
          </Fact>
        ) : null}
        {place.visitMinutes ? (
          <Fact label='Tham quan (ước tính)'>
            {durationLabel(place.visitMinutes)}
          </Fact>
        ) : null}
        {place.province && (
          <Fact label='Tỉnh, thành phố'>{place.province}</Fact>
        )}
      </dl>
      <a
        target='_blank'
        rel='noopener noreferrer'
        className='inline-flex min-h-11 items-center gap-1.5 text-sm font-bold text-primary hover:underline'
        href={`https://www.openstreetmap.org/?mlat=${place.lat}&mlon=${place.lon}#map=19/${place.lat}/${place.lon}`}
      >
        Xem trên OpenStreetMap <ExternalLinkIcon className='size-4' />
      </a>
      {tripId && !readOnly && (
        <div className='flex flex-wrap gap-2 border-t pt-3'>
          <p className='w-full text-sm text-muted-foreground'>
            {chosen.has(place.id)
              ? 'Mức bạn chọn trong khai báo của mình'
              : 'Thêm vào khai báo của bạn ở mức'}
          </p>
          {(['preferred', 'required'] as const).map(priority => (
            <Button
              key={priority}
              className='h-11'
              disabled={choose.isPending}
              onClick={() => choose.mutate(priority)}
              aria-pressed={chosen.get(place.id) === priority}
              variant={
                chosen.get(place.id) === priority ? 'default' : 'outline'
              }
            >
              {PRIORITY_LABEL[priority]}
            </Button>
          ))}
          {chosen.has(place.id) && (
            <Button
              variant='ghost'
              disabled={choose.isPending}
              onClick={() => choose.mutate(null)}
              className='h-11 text-destructive-text'
            >
              Bỏ
            </Button>
          )}
        </div>
      )}
    </div>
  );

  return (
    <div className='flex h-[calc(100dvh-61px)] min-h-0 flex-col'>
      {tripId && trip.data && (
        <div className='flex flex-wrap items-center gap-3 border-b bg-primary-tint-soft px-4 py-2 text-sm'>
          <Link
            href={ROUTES.TRIPS.TAB(tripId, 'declare')}
            className='flex items-center gap-1.5 font-bold text-primary hover:underline'
          >
            <ArrowLeftIcon className='size-4' /> Về khai báo · {trip.data.name}
          </Link>
          <span className='text-muted-foreground'>
            Đang chọn địa điểm cho chuyến đi này. Việc chọn chỉ dành cho bạn.
          </span>
        </div>
      )}

      <div className='relative flex min-h-0 flex-1'>
        <section
          aria-label='Bộ lọc và danh sách'
          className={cn(
            'relative z-10 flex min-h-0 w-full flex-col border-r bg-card md:w-[400px] md:shrink-0',
            // The map stays laid out underneath, so it never has to start over.
            (view === 'map' || place) && 'max-md:invisible'
          )}
        >
          <div className='min-h-0 flex-1 overflow-y-auto overscroll-contain'>
            <header className='relative isolate space-y-3 overflow-hidden bg-[#08223C] p-4 text-white'>
              {photo && (
                <Image
                  fill
                  alt=''
                  priority
                  src={photo}
                  className='-z-20 object-cover'
                  sizes='(min-width: 768px) 400px, 100vw'
                />
              )}
              <div className='absolute inset-0 -z-10 bg-[#08223C]/70' />
              <div className='flex items-start justify-between gap-3'>
                <div>
                  <h1 className='text-2xl font-bold tracking-[-0.02em]'>
                    Khám phá
                  </h1>
                  <p className='text-sm text-white/90'>
                    {filter.province ?? 'Khắp Việt Nam'}, dữ liệu từ
                    OpenStreetMap
                  </p>
                </div>
                <Link
                  href={ROUTES.PROPOSAL_NEW}
                  aria-label='Đề xuất địa điểm mới'
                  className='flex h-11 shrink-0 items-center gap-1.5 rounded-md bg-white px-3 text-sm font-bold text-foreground transition-colors outline-none hover:bg-primary-tint-soft focus-visible:ring-2 focus-visible:ring-white focus-visible:ring-offset-2 focus-visible:ring-offset-[#08223C]'
                >
                  <PlusIcon className='size-4' /> Đề xuất
                </Link>
              </div>
              <div className='relative'>
                <SearchIcon className='absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground' />
                <input
                  value={filter.q}
                  enterKeyHint='search'
                  aria-label='Tìm địa điểm'
                  placeholder='Tìm theo tên địa điểm…'
                  onChange={e => change({ q: e.target.value })}
                  className='h-12 w-full rounded-md border-0 bg-white pr-12 pl-10 text-base text-foreground outline-none placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-brand'
                />
                {filter.q && (
                  <button
                    type='button'
                    aria-label='Xoá từ khoá'
                    onClick={() => change({ q: '' })}
                    className='absolute top-0.5 right-0.5 grid size-11 place-items-center rounded-md text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring'
                  >
                    <XIcon className='size-4' />
                  </button>
                )}
              </div>
            </header>

            {places.data && (
              <>
                <ExploreFilters
                  counts={counts}
                  filter={filter}
                  onChange={change}
                  provinces={provinces}
                  chosen={tripId ? chosen.size : undefined}
                />
                <div className='flex min-h-11 items-center justify-between gap-3 px-4'>
                  <p role='status' className='tnum text-sm font-bold'>
                    {list.length} địa điểm
                  </p>
                  {isFiltering(filter) && (
                    <button
                      type='button'
                      onClick={clear}
                      className='min-h-11 text-sm font-bold text-primary hover:underline'
                    >
                      Xoá bộ lọc
                    </button>
                  )}
                </div>
              </>
            )}

            {places.isPending ? (
              <div className='space-y-3 p-4'>
                <Skeleton className='h-24' />
                <Skeleton className='h-11' />
                {[0, 1, 2, 3, 4].map(i => (
                  <Skeleton key={i} className='h-14' />
                ))}
              </div>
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
                description='Thử bỏ bớt bộ lọc, hoặc đề xuất địa điểm bạn đang tìm.'
                action={
                  <Button asChild className='h-11' variant='outline'>
                    <Link href={ROUTES.PROPOSAL_NEW}>Đề xuất địa điểm mới</Link>
                  </Button>
                }
              />
            ) : (
              <>
                <ul
                  className='divide-y border-t'
                  aria-label='Danh sách địa điểm'
                >
                  {list.slice(0, rows).map(p => (
                    <li key={p.id}>
                      <button
                        type='button'
                        id={`place-${p.id}`}
                        aria-pressed={selected === p.id}
                        onClick={() => setSelected(p.id)}
                        className={cn(
                          'flex w-full items-center gap-3 px-4 py-3 text-left transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset',
                          selected === p.id
                            ? 'bg-primary-tint'
                            : 'hover:bg-primary-tint-soft'
                        )}
                      >
                        <CategoryMark category={p.category} />
                        <span className='min-w-0 flex-1'>
                          <span className='block text-[15px] leading-snug font-bold'>
                            {p.name}
                          </span>
                          <span className='tnum block text-[13px] text-muted-foreground'>
                            {[
                              p.province,
                              p.visitMinutes &&
                                `khoảng ${durationLabel(p.visitMinutes)}`,
                            ]
                              .filter(Boolean)
                              .join(' · ')}
                          </span>
                        </span>
                        {chosen.has(p.id) && (
                          <span className='shrink-0 rounded-full bg-primary px-2 py-0.5 text-xs font-bold text-white'>
                            {PRIORITY_LABEL[chosen.get(p.id)!]}
                          </span>
                        )}
                      </button>
                    </li>
                  ))}
                </ul>
                <div className='max-md:pb-20'>
                  <LoadMore
                    loading={false}
                    hasMore={rows < list.length}
                    remaining={list.length - rows}
                    doneLabel='Đã hiện hết địa điểm.'
                    onLoad={() => setShown(rows + PAGE)}
                  />
                </div>
              </>
            )}
          </div>
        </section>

        <div className='relative min-w-0 flex-1 max-md:absolute max-md:inset-0'>
          <LazyLeafletMap
            current={0}
            others={dots}
            onSelect={noop}
            stops={NO_STOPS}
            picked={selected}
            onPick={setSelected}
            cardBelow={!cardBeside}
          />
          {/* Beside the picked dot where there is room, below it elsewhere. */}
          {detail && (
            <section
              aria-label='Chi tiết địa điểm'
              className='absolute inset-x-3 bottom-7 z-[1000] max-h-[50%] overflow-y-auto rounded-lg bg-card shadow-panel xl:inset-x-auto xl:top-3 xl:right-3 xl:bottom-auto xl:max-h-[calc(100%-3rem)] xl:w-[360px]'
            >
              {detail}
            </section>
          )}
        </div>

        {!place && (
          <Button
            onClick={() => setView(v => (v === 'map' ? 'list' : 'map'))}
            className='absolute bottom-8 left-1/2 z-20 h-12 -translate-x-1/2 rounded-full px-5 shadow-panel md:hidden'
          >
            {view === 'map' ? (
              <>
                <ListIcon /> Danh sách ({list.length})
              </>
            ) : (
              <>
                <MapIcon /> Bản đồ
              </>
            )}
          </Button>
        )}
      </div>
    </div>
  );
}
