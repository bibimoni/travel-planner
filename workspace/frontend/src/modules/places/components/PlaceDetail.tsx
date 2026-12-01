'use client';

import type { PlacePriority } from '@/modules/declarations/types';

import { useState } from 'react';

import Image from 'next/image';
import { toast } from 'sonner';
import {
  ClockIcon,
  PhoneIcon,
  GlobeIcon,
  ShieldCheckIcon,
  TriangleAlertIcon,
  ShieldQuestionIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { formatDm, formatVnd } from '@/shared/lib/format';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { CATEGORY_LABEL, RELIABILITY_LABEL } from '@/modules/places/constants';
import {
  usePlaceDetail,
  useChoosePlace,
  useRemovePlace,
} from '@/modules/places/services/places.query';

const NO_DATA = (
  <span className='text-subtle-foreground italic'>Chưa có dữ liệu</span>
);

/**
 * Place detail (UC-06-0002): hours, cost, reliability, contact, reviews, the
 * verification label and, per field, where it comes from and when it was
 * updated. Inside a trip it also shows the fit and lets a member choose the
 * place for themselves (UC-06-0003) or drop it (UC-06-0004).
 */
export function PlaceDetail({
  tripId,
  placeId,
  readOnly,
}: {
  placeId: string;
  tripId?: string;
  readOnly?: boolean;
}) {
  const {
    data: p,
    isError,
    refetch,
    isPending,
  } = usePlaceDetail(placeId, tripId);
  const choose = useChoosePlace(tripId ?? '');
  const remove = useRemovePlace(tripId ?? '');
  const [pickLevel, setPickLevel] = useState<PlacePriority>('preferred');
  const [error, setError] = useState<null | string>(null);
  const [confirmRemove, setConfirmRemove] = useState(false);

  if (isPending)
    return (
      <div className='space-y-3 p-4'>
        <Skeleton className='h-48' />
        <Skeleton className='h-6 w-2/3' />
        <Skeleton className='h-24' />
      </div>
    );
  if (isError) {
    return (
      <div className='p-6 text-center text-sm'>
        <p className='mb-2 font-semibold'>Chưa tải được địa điểm.</p>
        <Button size='sm' variant='outline' onClick={() => refetch()}>
          Tải lại
        </Button>
      </div>
    );
  }

  const inTrip = tripId ? p.inTrip : null;

  const onChoose = (priority: PlacePriority) => {
    setError(null);
    choose.mutate(
      { priority, placeId: p.id },
      {
        onError: e => setError(ApiError.from(e).message),
        onSuccess: () =>
          toast.success('Đã thêm vào yêu cầu của bạn.', {
            description:
              'Việc chọn chỉ dành cho bạn và không bảo đảm địa điểm được xếp vào phương án.',
          }),
      }
    );
  };

  return (
    <article className='pb-4'>
      <div className='relative aspect-[16/9] bg-secondary'>
        <Image
          fill
          priority
          alt={p.name}
          src={p.imageUrl}
          className='object-cover'
          sizes='(min-width: 1024px) 420px, 100vw'
        />
      </div>
      <div className='space-y-5 p-4'>
        <header>
          <p className='mb-1 flex flex-wrap items-center gap-2 text-xs font-bold text-primary'>
            {CATEGORY_LABEL[p.category]}
            {/* Unverified or discontinued are never shown as normal (NFR-16). */}
            {p.discontinued && (
              <Badge size='sm' variant='danger'>
                Ngừng hoạt động
              </Badge>
            )}
            {p.verified ? (
              <Badge size='sm' variant='success'>
                <ShieldCheckIcon /> Đã xác minh
              </Badge>
            ) : (
              <Badge size='sm' variant='warning'>
                <ShieldQuestionIcon /> Chưa xác minh
              </Badge>
            )}
          </p>
          <h2 className='text-2xl leading-tight font-bold tracking-[-0.02em]'>
            {p.name}
          </h2>
          <p
            className={cn(
              'mt-1 text-sm font-semibold',
              p.openNow ? 'text-primary' : 'text-kinetic-text'
            )}
          >
            {p.openLabel}
          </p>
          <p className='text-sm text-muted-foreground'>{p.address}</p>
        </header>

        <dl className='tnum grid grid-cols-3 divide-x rounded-md border text-center'>
          <div className='p-2.5'>
            <dt className='text-xs text-muted-foreground'>Tham quan</dt>
            <dd className='font-bold'>~{p.visitMinutes} phút</dd>
          </div>
          <div className='p-2.5'>
            <dt className='text-xs text-muted-foreground'>Chi phí</dt>
            <dd className='font-bold'>
              {p.cost ? formatVnd(p.cost) : 'Miễn phí'}
            </dd>
          </div>
          <div className='p-2.5'>
            <dt className='text-xs text-muted-foreground'>Khoảng cách</dt>
            <dd className='font-bold'>{p.distanceM} m</dd>
          </div>
        </dl>

        <section>
          <h3 className='mb-1 flex items-center gap-2 text-sm font-bold'>
            <ClockIcon className='size-4' /> Giờ mở cửa
          </h3>
          {p.hours.length ? (
            p.hours.map(h => (
              <p key={h} className='text-sm'>
                {h}
              </p>
            ))
          ) : (
            <p className='text-sm'>{NO_DATA}</p>
          )}
        </section>

        {p.note && (
          <p className='flex gap-2 rounded-md border border-warning/40 bg-warning-tint p-3 text-sm text-warning-text'>
            <TriangleAlertIcon className='mt-0.5 size-4 shrink-0' /> {p.note}
          </p>
        )}

        <section className='space-y-1.5 text-sm'>
          <h3 className='text-sm font-bold'>Thông tin thêm</h3>
          <p className='flex items-center gap-2'>
            <PhoneIcon className='size-4 text-muted-foreground' />{' '}
            {p.phone ?? NO_DATA}
          </p>
          <p className='flex items-center gap-2'>
            <GlobeIcon className='size-4 text-muted-foreground' />
            {p.website ? (
              <a
                target='_blank'
                href={p.website}
                rel='noopener noreferrer'
                className='font-semibold text-primary underline'
              >
                {p.website.replace(/^https?:\/\//, '')}
              </a>
            ) : (
              NO_DATA
            )}
          </p>
          <p>
            <span className='font-semibold'>Đánh giá: </span>
            {p.reviewSummary ?? NO_DATA}
          </p>
          <p>
            <span className='font-semibold'>Độ tin cậy dữ liệu: </span>
            {RELIABILITY_LABEL[p.reliability]}
          </p>
        </section>

        {inTrip && (
          <section className='rounded-lg border bg-primary-tint-soft p-3'>
            <p className='mb-2 text-sm font-semibold'>
              Mức phù hợp với nhóm:{' '}
              <span className='tnum text-primary'>{inTrip.fitScore}%</span>
            </p>
            {p.discontinued ? (
              <p className='text-sm text-muted-foreground'>
                Địa điểm đã ngừng hoạt động nên không đưa vào yêu cầu được.
              </p>
            ) : readOnly ? (
              <p className='text-sm text-muted-foreground'>
                Chuyến đi đã kết thúc nên không chọn thêm địa điểm được.
              </p>
            ) : inTrip.myChoice ? (
              <div className='space-y-2'>
                <p className='text-sm'>
                  Bạn đang chọn:{' '}
                  <strong>
                    {inTrip.myChoice === 'required' ? 'Bắt buộc' : 'Ưu tiên'}
                  </strong>
                </p>
                <div className='flex flex-wrap gap-2'>
                  <Button
                    size='sm'
                    variant='outline'
                    disabled={choose.isPending}
                    onClick={() =>
                      onChoose(
                        inTrip.myChoice === 'required'
                          ? 'preferred'
                          : 'required'
                      )
                    }
                  >
                    Đổi sang{' '}
                    {inTrip.myChoice === 'required' ? 'Ưu tiên' : 'Bắt buộc'}
                  </Button>
                  <Button
                    size='sm'
                    variant='outline'
                    className='text-destructive-text'
                    onClick={() => setConfirmRemove(true)}
                  >
                    Bỏ khỏi yêu cầu của tôi
                  </Button>
                </div>
              </div>
            ) : (
              <div className='space-y-2'>
                <p className='text-sm font-semibold'>Chọn cho chuyến đi</p>
                <div role='radiogroup' className='grid grid-cols-2 gap-2'>
                  {(
                    [
                      ['preferred', 'Ưu tiên', 'Nên có trong lịch'],
                      ['required', 'Bắt buộc', 'Phải có trong lịch'],
                    ] as const
                  ).map(([v, l, h]) => (
                    <button
                      key={v}
                      role='radio'
                      aria-checked={pickLevel === v}
                      onClick={() => setPickLevel(v)}
                      className={cn(
                        'rounded-md border-2 bg-card p-2 text-left text-sm',
                        pickLevel === v ? 'border-primary' : 'border-input'
                      )}
                    >
                      <strong className='block'>{l}</strong>
                      <span className='text-xs text-muted-foreground'>{h}</span>
                    </button>
                  ))}
                </div>
                <Button
                  className='w-full'
                  disabled={choose.isPending}
                  onClick={() => onChoose(pickLevel)}
                >
                  Thêm vào yêu cầu của tôi
                </Button>
                <p className='text-xs text-muted-foreground'>
                  Chọn địa điểm không bảo đảm địa điểm được xếp vào phương án
                  lịch trình.
                </p>
              </div>
            )}
            {error && <FormAlert className='mt-2'>{error}</FormAlert>}
          </section>
        )}

        <section>
          <h3 className='mb-1.5 text-sm font-bold'>
            Nguồn và thời điểm cập nhật
          </h3>
          <ul className='divide-y rounded-md border text-xs'>
            {p.sources.map(s => (
              <li
                key={s.field}
                className='flex items-center justify-between gap-3 px-3 py-1.5'
              >
                <span className='font-semibold'>{s.field}</span>
                <span className='text-right text-muted-foreground'>
                  {s.source} · {formatDm(s.updatedAt)}/
                  {new Date(s.updatedAt).getFullYear()}
                </span>
              </li>
            ))}
          </ul>
        </section>
      </div>

      <ConfirmDialog
        destructive
        open={confirmRemove}
        pending={remove.isPending}
        confirmLabel='Bỏ địa điểm'
        onOpenChange={setConfirmRemove}
        title='Bỏ địa điểm khỏi yêu cầu của bạn?'
        onConfirm={() =>
          remove.mutate(p.id, {
            onError: e => {
              setError(ApiError.from(e).message);
              setConfirmRemove(false);
            },
            onSuccess: () => {
              toast.success('Đã bỏ địa điểm.', {
                description:
                  'Thay đổi áp dụng cho lần lập lịch tiếp theo, không sửa phương án đang có.',
              });
              setConfirmRemove(false);
            },
          })
        }
      >
        <p>
          Địa điểm sẽ không còn trong yêu cầu của bạn. Thay đổi chỉ áp dụng cho
          lần lập lịch tiếp theo, phương án đang có không bị sửa.
        </p>
      </ConfirmDialog>
    </article>
  );
}
