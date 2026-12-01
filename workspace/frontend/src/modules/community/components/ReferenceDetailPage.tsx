'use client';

import { useState } from 'react';

import Link from 'next/link';
import Image from 'next/image';
import { toast } from 'sonner';
import { useRouter } from 'next/navigation';
import {
  EyeOffIcon,
  CopyPlusIcon,
  ArrowLeftIcon,
  ShieldQuestionIcon,
} from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { formatDm, formatVnd } from '@/shared/lib/format';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { TripCover } from '@/modules/trips/components/TripCover';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { PlaceDetailDialog } from '@/modules/places/components/PlaceDetailDialog';
import {
  useUseReference,
  useRemoveReference,
  useReferenceDetail,
} from '@/modules/community/services/community.query';

import { THEME_LABEL } from '../constants';

/** UC-09-0004 step 6: the itinerary day by day; create a trip from it (UC-09-0005); take it down (UC-09-0003). */
export function ReferenceDetailPage({ id }: { id: string }) {
  const router = useRouter();
  const { error, data: r, isError, isPending } = useReferenceDetail(id);
  const use = useUseReference();
  const remove = useRemoveReference();
  const [place, setPlace] = useState<null | string>(null);
  const [confirmRemove, setConfirmRemove] = useState(false);

  if (isPending)
    return (
      <div className='mx-auto max-w-[1100px] space-y-4 p-6'>
        <Skeleton className='h-72 rounded-xl' />
        <Skeleton className='h-96' />
      </div>
    );
  if (isError || !r) {
    return (
      <div className='container-app py-12'>
        <EmptyState
          title='Chuyến đi tham khảo không còn công khai'
          description={isError ? ApiError.from(error).message : undefined}
          action={
            <Button asChild variant='outline'>
              <Link href={ROUTES.COMMUNITY}>Về Cộng đồng</Link>
            </Button>
          }
        />
      </div>
    );
  }

  const create = () =>
    use.mutate(r.id, {
      onError: e => toast.error(ApiError.from(e).message),
      onSuccess: trip => {
        toast.success(
          'Đã tạo chuyến đi. Bạn là Trưởng nhóm, lịch trình được giữ làm Phương án A.'
        );
        router.push(ROUTES.TRIPS.DETAIL(trip.id));
      },
    });

  return (
    <div className='pb-16'>
      <section className='relative isolate overflow-hidden bg-[#0B2A44] text-white'>
        <div className='absolute inset-0 -z-20 animate-ken-burns'>
          <TripCover
            priority
            sizes='100vw'
            name={r.title}
            src={r.coverUrl}
            className='text-7xl'
          />
        </div>
        <div className='absolute inset-0 -z-10 bg-[linear-gradient(90deg,rgba(8,22,40,0.92)_0%,rgba(8,22,40,0.6)_55%,rgba(8,22,40,0.2)_100%)]' />
        <div className='mx-auto w-full max-w-[1100px] animate-rise-in px-4 pt-8 pb-12 md:px-8'>
          <Link
            href={ROUTES.COMMUNITY}
            className='mb-8 inline-flex items-center gap-1.5 text-sm font-semibold text-white/85 hover:text-white'
          >
            <ArrowLeftIcon className='size-4' /> Cộng đồng
          </Link>
          <div className='flex flex-wrap gap-2'>
            <span className='rounded-full bg-white/15 px-3 py-1 text-xs font-bold backdrop-blur'>
              {r.durationLabel}
            </span>
            {r.themes?.map(t => (
              <span
                key={t}
                className='rounded-full bg-white/15 px-3 py-1 text-xs font-bold backdrop-blur'
              >
                {THEME_LABEL[t]}
              </span>
            ))}
          </div>
          <h1 className='mt-3 max-w-3xl text-[36px] leading-[1.08] font-bold tracking-[-0.03em] md:text-[48px]'>
            {r.title}
          </h1>
          {r.description && (
            <p className='mt-3 max-w-2xl text-white/85'>{r.description}</p>
          )}
          <div className='mt-5 flex flex-wrap items-center gap-x-6 gap-y-2 text-sm text-white/85'>
            <span className='tnum'>
              {r.location} · {r.stopCount} điểm · ~{formatVnd(r.costPerPerson)}
              /người
            </span>
            {r.author && (
              <span className='flex items-center gap-2'>
                <UserAvatar size='xs' user={r.author} /> bởi {r.author.fullName}{' '}
                · {formatDm(r.publishedAt)}
              </span>
            )}
          </div>
          <div className='mt-6 flex flex-wrap gap-3'>
            <Button
              size='lg'
              onClick={create}
              variant='kinetic'
              disabled={use.isPending}
            >
              <CopyPlusIcon />{' '}
              {use.isPending ? 'Đang tạo…' : 'Tạo chuyến đi từ lịch trình này'}
            </Button>
            {r.mine && (
              <Button
                size='lg'
                variant='outline'
                onClick={() => setConfirmRemove(true)}
                className='border-white/40 bg-transparent text-white hover:bg-white/10'
              >
                Gỡ khỏi Cộng đồng
              </Button>
            )}
          </div>
        </div>
      </section>

      <div className='mx-auto mt-8 grid w-full max-w-[1100px] items-start gap-6 px-4 md:px-8 lg:grid-cols-[minmax(0,1fr)_300px]'>
        <div className='space-y-5'>
          {r.days.map((d, di) => (
            <section
              key={d.label}
              className='rounded-xl border border-border/60 bg-card p-5 shadow-card'
            >
              <h2 className='mb-4 flex items-center gap-3 text-lg font-bold'>
                <span className='grid size-8 place-items-center rounded-full bg-primary text-sm text-white'>
                  {di + 1}
                </span>
                {d.label}
              </h2>
              <ol className='relative space-y-3 before:absolute before:top-2 before:bottom-2 before:left-[59px] before:w-0.5 before:bg-border'>
                {d.stops.map(s => {
                  const clickable = !!s.placeId;
                  const inner = (
                    <>
                      <span className='tnum w-12 shrink-0 pt-1 text-sm font-bold'>
                        {s.time}
                      </span>
                      <span className='relative z-10 mt-1.5 size-3 shrink-0 rounded-full border-2 border-card bg-primary ring-2 ring-primary' />
                      {s.imageUrl && (
                        <span className='relative size-14 shrink-0 overflow-hidden rounded-lg'>
                          <Image
                            fill
                            alt=''
                            sizes='56px'
                            src={s.imageUrl}
                            className='object-cover'
                          />
                        </span>
                      )}
                      <span className='min-w-0 flex-1'>
                        <span className='block font-semibold'>{s.name}</span>
                        <span className='block text-sm text-muted-foreground'>
                          {s.detail || ' '}
                        </span>
                        {s.unverified && (
                          <span className='mt-1 inline-flex items-center gap-1 text-xs font-semibold text-warning-text'>
                            <ShieldQuestionIcon className='size-3.5' /> Chưa xác
                            minh dữ liệu
                          </span>
                        )}
                      </span>
                    </>
                  );
                  return (
                    <li key={s.id}>
                      {clickable ? (
                        <button
                          type='button'
                          onClick={() => setPlace(s.placeId!)}
                          className='flex w-full items-start gap-3 rounded-lg p-1 text-left transition-colors hover:bg-secondary'
                        >
                          {inner}
                        </button>
                      ) : (
                        <div className='flex items-start gap-3 p-1'>
                          {inner}
                        </div>
                      )}
                    </li>
                  );
                })}
              </ol>
            </section>
          ))}
        </div>
        <aside className='space-y-4 lg:sticky lg:top-20'>
          <section className='rounded-xl border border-border/60 bg-card p-4 shadow-card'>
            <h2 className='font-bold'>Dùng lịch trình này</h2>
            <p className='mt-1 text-sm text-muted-foreground'>
              Tạo chuyến đi mới, bạn là Trưởng nhóm. Lịch trình được giữ làm
              Phương án A, bạn mời bạn bè rồi chỉnh lại cho nhóm.
            </p>
            <Button
              onClick={create}
              className='mt-3 w-full'
              disabled={use.isPending}
            >
              Tạo chuyến đi
            </Button>
          </section>
          <p className='flex items-start gap-2 rounded-lg bg-secondary p-3 text-xs text-muted-foreground'>
            <EyeOffIcon className='mt-0.5 size-4 shrink-0' />
            Chỉ địa điểm, thứ tự và thời gian được chia sẻ. Thành viên, tin nhắn
            và yêu cầu cá nhân của nhóm đăng không hiện ở đây.
          </p>
        </aside>
      </div>

      <PlaceDetailDialog placeId={place} onClose={() => setPlace(null)} />
      <ConfirmDialog
        destructive
        open={confirmRemove}
        pending={remove.isPending}
        title='Gỡ khỏi Cộng đồng?'
        onOpenChange={setConfirmRemove}
        confirmLabel='Gỡ chuyến đi tham khảo'
        onConfirm={() =>
          remove.mutate(r.id, {
            onError: e => {
              toast.error(ApiError.from(e).message);
              setConfirmRemove(false);
            },
            onSuccess: () => {
              toast.success('Đã gỡ chuyến đi tham khảo.');
              router.replace(ROUTES.COMMUNITY);
            },
          })
        }
      >
        <p>
          Chuyến đi tham khảo rời khỏi danh sách công khai và không ai tạo
          chuyến đi mới từ nó được nữa. Chuyến đi gốc của nhóm giữ nguyên.
        </p>
      </ConfirmDialog>
    </div>
  );
}
