'use client';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import dynamic from 'next/dynamic';
import { PlusIcon, SearchIcon, ArrowLeftIcon } from 'lucide-react';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { LoadMore } from '@/shared/components/LoadMore';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { ChoiceChip } from '@/shared/components/ChoiceChip';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { useTrip } from '@/modules/trips/services/trips.query';
import { useMapPlaces } from '@/modules/assistant-mock/useMapPlaces';
import { ginDeclarationsApi } from '@/modules/declarations/services/declarations.gin';
import {
  categoryLabel,
  distanceLabel,
  durationLabel,
} from '@/modules/assistant-mock/planView';
import {
  declarationKeys,
  useMyDeclaration,
} from '@/modules/declarations/services/declarations.query';

const LeafletMap = dynamic(() => import('@/shared/components/LeafletMap'), {
  ssr: false,
});

const fold = (text: string) =>
  text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').replace(/đ/g, 'd');

const PRIORITY_LABEL = { preferred: 'Ưu tiên', required: 'Bắt buộc' };
type Priority = keyof typeof PRIORITY_LABEL;

const PAGE = 10;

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
    <div className='py-2.5'>
      <dt className='text-xs text-muted-foreground'>{label}</dt>
      <dd className='font-semibold'>{children}</dd>
    </div>
  );
}

/** Khám phá over the places plans are really built from. */
export function GinExplorePage({ tripId }: { tripId?: string }) {
  const places = useMapPlaces();
  const trip = useTrip(tripId ?? '');
  const mine = useMyDeclaration(tripId ?? '');
  const client = useQueryClient();
  const [q, setQ] = useState('');
  const [selected, setSelected] = useState<null | string>(null);
  const [categories, setCategories] = useState<string[]>([]);

  const all = places.data?.filter(p => !p.base) ?? [];
  const [shown, setShown] = useState(PAGE);
  const list = all.filter(
    p =>
      fold(p.name).includes(fold(q)) &&
      (!categories.length || categories.includes(p.category ?? ''))
  );
  const place = all.find(p => p.id === selected);
  const lodging = places.data?.find(p => p.base);
  const wide = useMediaQuery('(min-width: 1280px)');
  const chosen = new Map(mine.data?.places.map(p => [p.placeId, p.priority]));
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

  const detail = place && (
    <div className='space-y-4 p-5'>
      <div>
        <p className='text-xs font-bold tracking-wide text-primary uppercase'>
          {categoryLabel(place.category)}
        </p>
        <h2 className='mt-1 text-xl font-bold'>{place.name}</h2>
      </div>
      <dl className='divide-y text-sm'>
        {place.windows?.length ? (
          <Fact label='Giờ mở cửa (ước tính)'>
            {place.windows
              .map(w => `${clock(w.openMinute)} – ${clock(w.closeMinute)}`)
              .join(', ')}
          </Fact>
        ) : null}
        {place.visitMinutes ? (
          <Fact label='Thời gian tham quan (ước tính)'>
            {durationLabel(place.visitMinutes)}
          </Fact>
        ) : null}
        {lodging && (
          <Fact label={`Cách ${lodging.name}`}>
            {distanceLabel(lodging, place)}
          </Fact>
        )}
      </dl>
      <a
        target='_blank'
        rel='noopener noreferrer'
        className='inline-block text-sm font-bold text-primary underline'
        href={`https://www.openstreetmap.org/?mlat=${place.lat}&mlon=${place.lon}#map=19/${place.lat}/${place.lon}`}
      >
        Xem trên OpenStreetMap
      </a>
      {tripId && !readOnly && (
        <div className='flex flex-wrap gap-2 border-t pt-4'>
          {(['preferred', 'required'] as const).map(priority => (
            <Button
              key={priority}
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
              className='text-destructive-text'
              onClick={() => choose.mutate(null)}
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

      <div className='relative isolate flex flex-wrap items-center gap-x-6 gap-y-3 overflow-hidden bg-[#0B2A44] px-4 py-5 text-white md:px-6'>
        <div className='absolute inset-0 -z-10 bg-[radial-gradient(120%_200%_at_0%_0%,#1FABEC_0%,#0B72B9_45%,#0B2A44_100%)]' />
        <div>
          <h1 className='text-2xl font-bold tracking-[-0.02em] md:text-[28px]'>
            Khám phá
          </h1>
          <p className='text-sm text-white/80'>
            Địa điểm khu Hồ Hoàn Kiếm, dữ liệu từ OpenStreetMap
          </p>
        </div>
        <div className='relative w-full sm:ml-auto sm:w-96'>
          <SearchIcon className='absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-subtle-foreground' />
          <input
            value={q}
            aria-label='Tìm địa điểm'
            placeholder='Tìm theo tên địa điểm…'
            onChange={e => {
              setQ(e.target.value);
              setShown(PAGE);
            }}
            className='h-11 w-full rounded-full border-0 bg-white pr-4 pl-10 text-sm text-foreground shadow-panel outline-none focus-visible:ring-2 focus-visible:ring-brand'
          />
        </div>
        <Link
          href={ROUTES.PROPOSAL_NEW}
          className='flex h-11 items-center gap-1.5 rounded-full bg-kinetic px-4 text-sm font-bold text-white shadow-panel transition-colors hover:bg-kinetic-hover'
        >
          <PlusIcon className='size-4' /> Đề xuất địa điểm mới
        </Link>
      </div>

      <div className='flex flex-wrap items-center gap-2 border-b bg-card px-4 py-3'>
        {[...new Set(all.map(p => p.category ?? ''))].sort().map(c => (
          <ChoiceChip
            key={c}
            className='h-9 px-3 text-[13px]'
            selected={categories.includes(c)}
            onToggle={() => {
              setShown(PAGE);
              setCategories(cs =>
                cs.includes(c) ? cs.filter(x => x !== c) : [...cs, c]
              );
            }}
          >
            {categoryLabel(c)}
          </ChoiceChip>
        ))}
        <span className='tnum ml-auto text-sm text-muted-foreground'>
          {list.length} địa điểm
        </span>
      </div>

      <div className='grid min-h-0 flex-1 grid-rows-[minmax(0,1fr)_minmax(0,1fr)] lg:grid-cols-[360px_1fr] lg:grid-rows-1 xl:grid-cols-[360px_1fr_380px]'>
        <ul
          aria-label='Danh sách địa điểm'
          className='min-h-0 space-y-2 overflow-y-auto border-r bg-background p-3'
        >
          {places.isPending ? (
            [0, 1, 2, 3].map(i => <Skeleton key={i} className='h-20' />)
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
            list.slice(0, shown).map(p => (
              <li key={p.id}>
                <button
                  type='button'
                  aria-pressed={selected === p.id}
                  onClick={() => setSelected(p.id)}
                  className={cn(
                    'flex w-full items-center gap-3 rounded-lg border bg-card p-3 text-left shadow-card',
                    selected === p.id && 'border-primary bg-primary-tint-soft'
                  )}
                >
                  <span className='min-w-0 flex-1'>
                    <span className='block text-xs text-muted-foreground'>
                      {categoryLabel(p.category)}
                    </span>
                    <span className='block text-sm font-bold'>{p.name}</span>
                  </span>
                  {chosen.has(p.id) && (
                    <span className='shrink-0 rounded-full bg-primary-tint px-2 py-0.5 text-xs font-bold text-primary'>
                      {PRIORITY_LABEL[chosen.get(p.id)!]}
                    </span>
                  )}
                </button>
              </li>
            ))
          )}
          {list.length > 0 && (
            <li>
              <LoadMore
                loading={false}
                hasMore={shown < list.length}
                remaining={list.length - shown}
                doneLabel='Đã hiện hết địa điểm.'
                onLoad={() => setShown(n => n + PAGE)}
              />
            </li>
          )}
        </ul>

        <div className='relative order-first min-h-0 lg:order-none'>
          <LeafletMap
            stops={[]}
            current={0}
            picked={selected}
            onSelect={() => {}}
            onPick={setSelected}
            others={list.map(p => ({
              id: p.id,
              lat: p.lat,
              lon: p.lon,
              title: p.name,
              detail: categoryLabel(p.category),
            }))}
          />
          {place && !wide && (
            <div className='absolute inset-x-3 bottom-7 z-[1000] max-h-[60%] overflow-y-auto rounded-lg bg-card shadow-panel'>
              {detail}
            </div>
          )}
        </div>

        <aside className='hidden min-h-0 overflow-y-auto border-l bg-card xl:block'>
          {detail ?? (
            <p className='p-6 text-center text-sm text-muted-foreground'>
              Chọn một địa điểm để xem chi tiết.
            </p>
          )}
        </aside>
      </div>
    </div>
  );
}
