'use client';

import type { ReferenceFilters } from '@/modules/community/types';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { ChevronRightIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { Button } from '@/shared/components/ui/button';
import { LoadMore } from '@/shared/components/LoadMore';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { TripCover } from '@/modules/trips/components/TripCover';
import {
  usePublishable,
  useProposalPages,
  useReferenceList,
  useInfiniteReferences,
} from '@/modules/community/services/community.query';

import { ReferenceCard } from './ReferenceCard';
import { ReferenceFilterBar } from './ReferenceFilterBar';

/** Cộng đồng (5page frame p5-00, UC-09): reference trips, publish, propose places. */
export function CommunityPage() {
  const [filters, setFilters] = useState<ReferenceFilters>({});
  const list = useInfiniteReferences({
    ...filters,
    q: filters.q?.trim() || undefined,
  });
  const items = list.data?.pages.flatMap(p => p.items) ?? [];
  const total = list.data?.pages[0]?.meta.total ?? 0;
  const all = useReferenceList({});
  const publishable = usePublishable();
  const proposalTotal = useProposalPages().data?.pages[0]?.meta.total ?? 0;
  const needsInfo =
    useProposalPages('needs_info').data?.pages[0]?.meta.total ?? 0;

  const toPublish = publishable.data?.filter(p => !p.publicId) ?? [];
  const ready = toPublish[0];
  const filtered = Object.values(filters).some(v =>
    Array.isArray(v) ? v.length : v
  );

  return (
    <div className='pb-16'>
      {/* Hero */}
      <section className='relative isolate overflow-hidden bg-[#0B2A44] text-white'>
        <div className='absolute inset-0 -z-20 animate-ken-burns'>
          <Image
            fill
            alt=''
            priority
            sizes='100vw'
            className='object-cover'
            src='/images/places/nha-hat-lon.jpg'
          />
        </div>
        <div className='absolute inset-0 -z-10 bg-[linear-gradient(90deg,rgba(8,22,40,0.9)_0%,rgba(8,22,40,0.6)_50%,rgba(8,22,40,0.15)_100%)]' />
        <div className='mx-auto w-full max-w-[1320px] animate-rise-in px-4 pt-14 pb-20 md:px-8'>
          <p className='mb-2 text-xs font-bold tracking-[0.08em] text-white/75 uppercase'>
            Cộng đồng
          </p>
          <h1 className='max-w-2xl text-[40px] leading-[1.05] font-bold tracking-[-0.03em] md:text-[52px]'>
            Chuyến đi tham khảo từ các nhóm đã đi
          </h1>
          <p className='mt-3 max-w-xl text-white/85'>
            Lịch trình thật do các nhóm chia sẻ. Chọn một lịch trình để tạo
            chuyến đi mới, rồi chỉnh lại cho nhóm bạn.
          </p>
        </div>
      </section>

      {/* Filters overlap the hero */}
      <div className='relative mx-auto -mt-8 w-full max-w-[1320px] px-4 md:px-8'>
        <ReferenceFilterBar
          value={filters}
          all={all.data ?? []}
          onChange={setFilters}
          resultCount={list.data ? total : undefined}
        />
      </div>

      <div className='mx-auto mt-8 grid w-full max-w-[1320px] items-start gap-6 px-4 md:px-8 lg:grid-cols-[minmax(0,1fr)_320px]'>
        {/* Masonry list */}
        <section aria-label='Chuyến đi tham khảo'>
          {list.isPending ? (
            <div className='grid gap-5 sm:grid-cols-2 xl:grid-cols-3'>
              {[0, 1, 2].map(i => (
                <Skeleton key={i} className='h-80 rounded-xl' />
              ))}
            </div>
          ) : list.isError ? (
            <EmptyState
              title='Chưa tải được chuyến đi tham khảo'
              action={
                <Button variant='outline' onClick={() => list.refetch()}>
                  Tải lại
                </Button>
              }
            />
          ) : items.length === 0 ? (
            <EmptyState
              title='Không có chuyến đi tham khảo nào khớp'
              description='Thử bỏ bớt bộ lọc hoặc tìm từ khóa khác.'
              action={
                filtered ? (
                  <Button variant='outline' onClick={() => setFilters({})}>
                    Bỏ bộ lọc
                  </Button>
                ) : undefined
              }
            />
          ) : (
            <div className='gap-5 sm:columns-2 xl:columns-3 [&>*]:mb-5 [&>*]:break-inside-avoid'>
              {items.map((r, i) => (
                <Reveal key={r.id} index={i % 3}>
                  <ReferenceCard trip={r} index={i} />
                </Reveal>
              ))}
            </div>
          )}
          {items.length > 0 && (
            <LoadMore
              hasMore={!!list.hasNextPage}
              remaining={total - items.length}
              loading={list.isFetchingNextPage}
              onLoad={() => list.fetchNextPage()}
              doneLabel='Đã hiện hết chuyến đi tham khảo.'
            />
          )}
        </section>

        <aside className='space-y-5 lg:sticky lg:top-20'>
          {/* UC-09-0002: publish a finished trip */}
          {ready && (
            <section className='overflow-hidden rounded-xl border border-border/60 bg-card shadow-card'>
              <div className='relative aspect-[16/9] bg-secondary'>
                <TripCover
                  sizes='320px'
                  name={ready.name}
                  src={ready.coverUrl}
                  className='text-4xl'
                />
              </div>
              <div className='space-y-2 p-4'>
                <h2 className='font-bold'>
                  {ready.status === 'ended'
                    ? 'Chuyến đi của bạn vừa kết thúc'
                    : 'Chia sẻ lịch trình của bạn'}
                </h2>
                <p className='text-sm text-muted-foreground'>
                  “{ready.name}” đã có lịch trình. Đăng để các nhóm khác tham
                  khảo?
                </p>
                <Button asChild className='w-full'>
                  <Link href={ROUTES.PUBLISH_REFERENCE(ready.tripId)}>
                    Đăng chuyến đi tham khảo
                  </Link>
                </Button>
              </div>
            </section>
          )}

          {/* UC-09-0001: propose a place (own pages, see sitemap) */}
          <section className='rounded-xl border border-border/60 bg-card p-4 shadow-card'>
            <h2 className='font-bold'>Biết một chỗ hay chưa có trên bản đồ?</h2>
            <p className='mt-1 text-sm text-muted-foreground'>
              Quán nhỏ trong ngõ, góc chụp ảnh đẹp… Gửi để đội ngũ HarmoTrek
              kiểm tra và thêm vào bản đồ.
            </p>
            <Button asChild variant='outline' className='mt-3 w-full'>
              <Link href={ROUTES.PROPOSAL_NEW}>Đề xuất địa điểm mới</Link>
            </Button>
            {proposalTotal > 0 && (
              <Link
                href={ROUTES.PROPOSALS}
                className='mt-3 flex items-center justify-between gap-2 rounded-lg bg-secondary px-3 py-2.5 text-sm hover:bg-secondary/70'
              >
                <span>
                  <span className='font-semibold'>
                    Đề xuất của bạn · {proposalTotal}
                  </span>
                  {needsInfo > 0 && (
                    <span className='block text-xs font-bold text-kinetic-text'>
                      {needsInfo} cần bổ sung
                    </span>
                  )}
                </span>
                <ChevronRightIcon className='size-4 text-muted-foreground' />
              </Link>
            )}
          </section>
        </aside>
      </div>
    </div>
  );
}
