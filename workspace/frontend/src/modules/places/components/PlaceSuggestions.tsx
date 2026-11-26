'use client';

import { useState } from 'react';

import Link from 'next/link';
import { LockIcon, SparklesIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { formatDm } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { CATEGORY_LABEL } from '@/modules/places/constants';
import { ContentCard } from '@/shared/components/ContentCard';
import { usePlaceSuggestions } from '@/modules/places/services/places.query';

import { PlaceDetailDialog } from './PlaceDetailDialog';

/**
 * Private ranked place suggestions for the requester (UC-06-0001): each with
 * its fit, the reasons and the data source. Nothing is shown to the group.
 */
export function PlaceSuggestions({
  tripId,
  readOnly,
  onOpenDeclare,
}: {
  tripId: string;
  readOnly: boolean;
  onOpenDeclare: () => void;
}) {
  const [asked, setAsked] = useState(false);
  const [open, setOpen] = useState<null | string>(null);
  const q = usePlaceSuggestions(tripId, asked);
  const err = q.error ? ApiError.from(q.error) : null;

  return (
    <section
      aria-label='Gợi ý địa điểm'
      className='mt-6 rounded-lg border border-private/40 bg-private-tint p-3'
    >
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <h3 className='flex items-center gap-1.5 font-bold text-private'>
          <LockIcon className='size-4' /> Gợi ý địa điểm cho riêng bạn
        </h3>
        <div className='flex gap-2'>
          <Button asChild size='sm' variant='outline'>
            <Link href={`${ROUTES.EXPLORE}?trip=${tripId}`}>Khám phá thêm</Link>
          </Button>
          <Button
            size='sm'
            disabled={q.isFetching}
            onClick={() => (asked ? q.refetch() : setAsked(true))}
          >
            <SparklesIcon /> {asked ? 'Gợi ý lại' : 'Gợi ý địa điểm'}
          </Button>
        </div>
      </div>

      {!asked && (
        <p className='mt-2 text-sm text-muted-foreground'>
          Xếp theo sở thích và yêu cầu cá nhân của bạn. Chỉ bạn thấy danh sách
          này.
        </p>
      )}
      {q.isFetching && (
        <div className='mt-3 space-y-2'>
          <Skeleton className='h-20' />
          <Skeleton className='h-20' />
        </div>
      )}

      {err && !q.isFetching && (
        <div role='alert' className='mt-3 rounded-md bg-card p-3 text-sm'>
          <p>{err.message}</p>
          {err.code === 'NEED_INPUT' && (
            <Button size='sm' className='mt-2' onClick={onOpenDeclare}>
              Khai báo yêu cầu
            </Button>
          )}
        </div>
      )}

      {q.data &&
        !q.isFetching &&
        (q.data.items.length === 0 ? (
          <p className='mt-3 text-sm'>
            Chưa có địa điểm nào khớp. Hãy nới yêu cầu cá nhân hoặc mở Khám phá.
          </p>
        ) : (
          <>
            <ul className='mt-3 space-y-2'>
              {q.data.items.map(({ place, reasons, fitScore }, i) => (
                <li key={place.id}>
                  <button
                    type='button'
                    onClick={() => setOpen(place.id)}
                    className='block w-full text-left'
                  >
                    <ContentCard
                      size='sm'
                      interactive
                      subtitleLines={2}
                      title={place.name}
                      layout='horizontal'
                      imageAlt={place.name}
                      image={place.imageUrl}
                      subtitle={reasons.slice(0, 2).join(' · ')}
                      eyebrow={`${i + 1} · ${CATEGORY_LABEL[place.category]}`}
                      aside={
                        <span className='tnum font-bold text-primary'>
                          {fitScore}%
                        </span>
                      }
                    />
                  </button>
                </li>
              ))}
            </ul>
            <p className='mt-2 text-xs text-muted-foreground'>
              Nguồn: {q.data.source} · cập nhật {formatDm(q.data.generatedAt)} ·
              xếp theo{' '}
              {q.data.basis === 'group'
                ? 'nhu cầu chung của nhóm và yêu cầu của bạn'
                : 'yêu cầu của bạn'}
              .
            </p>
          </>
        ))}
      <PlaceDetailDialog
        placeId={open}
        tripId={tripId}
        readOnly={readOnly}
        onClose={() => setOpen(null)}
      />
    </section>
  );
}
