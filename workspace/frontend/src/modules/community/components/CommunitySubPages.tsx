'use client';

import type { ProposalStatus } from '@/modules/community/types';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { useRouter, useSearchParams } from 'next/navigation';
import { PlusIcon, ArrowLeftIcon, ChevronRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { formatDm } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { LoadMore } from '@/shared/components/LoadMore';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { CATEGORY_LABEL } from '@/modules/places/constants';
import { PageHero, heroButton } from '@/shared/components/PageHero';
import {
  useProposal,
  usePublishable,
  useProposalPages,
} from '@/modules/community/services/community.query';

import { PROPOSAL_STATUS } from '../constants';
import { PublishDialog } from './PublishDialog';
import { ProposalDialog } from './ProposalDialog';

const Back = ({ href, label }: { href: string; label: string }) => (
  <Link
    href={href}
    className='mb-4 inline-flex items-center gap-1.5 text-sm font-bold text-primary hover:underline'
  >
    <ArrowLeftIcon className='size-4' /> {label}
  </Link>
);

/** /community/publish (sitemap "Đăng chuyến đi tham khảo", UC-09-0002). ?trip= picks the trip. */
export function PublishPage() {
  const router = useRouter();
  const tripId = useSearchParams().get('trip') ?? undefined;
  const publishable = usePublishable();
  const trips = publishable.data?.filter(p => !p.publicId) ?? [];

  return (
    <div className='container-app max-w-4xl py-8'>
      <Back label='Cộng đồng' href={ROUTES.COMMUNITY} />
      {publishable.isPending ? (
        <Skeleton className='h-96 rounded-xl' />
      ) : trips.length === 0 ? (
        <EmptyState
          title='Chưa có chuyến đi nào để đăng'
          description='Chỉ chuyến đi đã chốt lịch trình mới đăng được, và mỗi chuyến đi có tối đa một bản công khai.'
          action={
            <Button asChild variant='outline'>
              <Link href={ROUTES.TRIPS.LIST}>Xem chuyến đi của bạn</Link>
            </Button>
          }
        />
      ) : (
        <PublishDialog
          open
          asPage
          trips={trips}
          initialTripId={tripId}
          onOpenChange={() => router.push(ROUTES.COMMUNITY)}
          onPublished={id => router.push(ROUTES.REFERENCE_TRIP(id))}
        />
      )}
    </div>
  );
}

/** /community/proposals/new (sitemap "Đề xuất địa điểm mới", UC-09-0001). */
export function NewProposalPage() {
  const router = useRouter();
  return (
    <div className='container-app max-w-4xl py-8'>
      <Back href={ROUTES.PROPOSALS} label='Đề xuất của bạn' />
      <ProposalDialog
        asPage
        proposal='new'
        onClose={() => router.push(ROUTES.PROPOSALS)}
      />
    </div>
  );
}

/** /community/proposals/:id: view one proposal; fix and resend it when it needs more info (4.2). */
export function ProposalPage({ id }: { id: string }) {
  const router = useRouter();
  const { error, data: p, isError, isPending } = useProposal(id);

  return (
    <div className='container-app max-w-4xl py-8'>
      <Back href={ROUTES.PROPOSALS} label='Đề xuất của bạn' />
      {isPending ? (
        <Skeleton className='h-96 rounded-xl' />
      ) : isError || !p ? (
        <EmptyState
          title='Không tìm thấy đề xuất'
          description={isError ? ApiError.from(error).message : undefined}
        />
      ) : p.status === 'needs_info' ? (
        <ProposalDialog
          asPage
          proposal={p}
          onClose={() => router.push(ROUTES.PROPOSALS)}
        />
      ) : (
        <article className='overflow-hidden rounded-xl border border-border/60 bg-card shadow-card md:grid md:grid-cols-[320px_1fr]'>
          <div className='relative aspect-[4/3] bg-secondary md:aspect-auto'>
            <Image
              fill
              alt={p.name}
              sizes='320px'
              src={p.photoUrl}
              className='object-cover'
              unoptimized={p.photoUrl.startsWith('data:')}
            />
          </div>
          <div className='space-y-4 p-5 md:p-6'>
            <div className='flex flex-wrap items-start justify-between gap-3'>
              <div>
                <p className='text-xs font-bold text-primary'>
                  {CATEGORY_LABEL[p.category]}
                </p>
                <h1 className='text-2xl font-bold tracking-[-0.02em]'>
                  {p.name}
                </h1>
                <p className='text-sm text-muted-foreground'>
                  {p.address} · gửi {formatDm(p.createdAt)}
                </p>
              </div>
              <span
                className={cn(
                  'rounded-full px-2.5 py-1 text-xs font-bold',
                  PROPOSAL_STATUS[p.status].className
                )}
              >
                {PROPOSAL_STATUS[p.status].label}
              </span>
            </div>
            {p.reason && (
              <p className='rounded-md bg-secondary p-3 text-sm'>
                Lý do: {p.reason}
              </p>
            )}
            <dl className='grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2'>
              {(
                [
                  ['Giờ mở cửa', p.hours],
                  ['Chi phí', p.cost],
                  ['Nguồn', p.source],
                  ['Ghi chú', p.note],
                ] as const
              ).map(([k, v]) => (
                <div key={k}>
                  <dt className='text-muted-foreground'>{k}</dt>
                  <dd className='font-medium'>
                    {v || (
                      <span className='text-subtle-foreground italic'>
                        Chưa có dữ liệu
                      </span>
                    )}
                  </dd>
                </div>
              ))}
            </dl>
            {p.status === 'pending' && (
              <p className='text-sm text-muted-foreground'>
                Đội ngũ HarmoTrek đang kiểm tra, thường trong 2–3 ngày. Đề xuất
                chưa duyệt không được dùng để lập lịch.
              </p>
            )}
          </div>
        </article>
      )}
    </div>
  );
}

const FILTERS: { label: string; value?: ProposalStatus }[] = [
  { label: 'Tất cả' },
  { value: 'needs_info', label: 'Cần bổ sung' },
  { value: 'pending', label: 'Đang chờ duyệt' },
  { value: 'approved', label: 'Đã duyệt' },
  { value: 'rejected', label: 'Bị từ chối' },
];

/** /community/proposals: every proposal of mine with its state (UC-09-0001 4.1), paged. */
export function ProposalsPage() {
  const [status, setStatus] = useState<ProposalStatus>();
  const pages = useProposalPages(status);
  const items = pages.data?.pages.flatMap(p => p.items) ?? [];
  const total = pages.data?.pages[0]?.meta.total ?? 0;

  return (
    <div className='pb-16'>
      <PageHero
        eyebrow='Cộng đồng'
        title='Đề xuất của bạn'
        description='Các địa điểm bạn đã gửi để đội ngũ HarmoTrek kiểm tra và thêm vào bản đồ.'
        actions={
          <Button asChild size='lg' className={heroButton}>
            <Link href={ROUTES.PROPOSAL_NEW}>
              <PlusIcon /> Đề xuất địa điểm mới
            </Link>
          </Button>
        }
      >
        <div className='mx-auto max-w-3xl overflow-hidden rounded-xl bg-card shadow-panel'>
          <div
            role='group'
            aria-label='Trạng thái'
            className='flex gap-1.5 overflow-x-auto border-b p-3'
          >
            {FILTERS.map(f => (
              <button
                key={f.label}
                type='button'
                aria-pressed={status === f.value}
                onClick={() => setStatus(f.value)}
                className={cn(
                  'h-9 shrink-0 rounded-full border px-3.5 text-sm font-semibold',
                  status === f.value
                    ? 'border-ink bg-ink text-white'
                    : 'border-input bg-card hover:border-primary'
                )}
              >
                {f.label}
              </button>
            ))}
          </div>
          {pages.isPending ? (
            <div className='space-y-2 p-4'>
              {[0, 1, 2].map(i => (
                <Skeleton key={i} className='h-16' />
              ))}
            </div>
          ) : items.length === 0 ? (
            <EmptyState
              title={
                status
                  ? 'Không có đề xuất nào ở trạng thái này'
                  : 'Bạn chưa gửi đề xuất nào'
              }
              action={
                !status ? (
                  <Button asChild>
                    <Link href={ROUTES.PROPOSAL_NEW}>Đề xuất địa điểm mới</Link>
                  </Button>
                ) : undefined
              }
            />
          ) : (
            <ul className='divide-y'>
              {items.map(p => (
                <li key={p.id}>
                  <Link
                    href={ROUTES.PROPOSAL(p.id)}
                    className='flex items-center gap-3 p-4 transition-colors hover:bg-secondary'
                  >
                    <span className='relative size-14 shrink-0 overflow-hidden rounded-lg bg-secondary'>
                      <Image
                        fill
                        alt=''
                        sizes='56px'
                        src={p.photoUrl}
                        className='object-cover'
                        unoptimized={p.photoUrl.startsWith('data:')}
                      />
                    </span>
                    <span className='min-w-0 flex-1'>
                      <span className='flex flex-wrap items-center gap-2'>
                        <span className='font-semibold'>{p.name}</span>
                        <span
                          className={cn(
                            'rounded-full px-2 py-0.5 text-[11px] font-bold',
                            PROPOSAL_STATUS[p.status].className
                          )}
                        >
                          {PROPOSAL_STATUS[p.status].label}
                        </span>
                      </span>
                      <span className='block truncate text-sm text-muted-foreground'>
                        {p.reason
                          ? `Lý do: ${p.reason}`
                          : `${CATEGORY_LABEL[p.category]} · ${p.address}`}
                      </span>
                      {p.status === 'needs_info' && (
                        <span className='text-xs font-bold text-primary'>
                          Bổ sung và gửi lại
                        </span>
                      )}
                    </span>
                    <span className='hidden text-xs text-muted-foreground sm:block'>
                      {formatDm(p.createdAt)}
                    </span>
                    <ChevronRightIcon className='size-4 shrink-0 text-muted-foreground' />
                  </Link>
                </li>
              ))}
            </ul>
          )}
          {items.length > 0 && (
            <div className='border-t'>
              <LoadMore
                hasMore={!!pages.hasNextPage}
                doneLabel={`${total} đề xuất`}
                remaining={total - items.length}
                loading={pages.isFetchingNextPage}
                onLoad={() => pages.fetchNextPage()}
              />
            </div>
          )}
        </div>
      </PageHero>
    </div>
  );
}
