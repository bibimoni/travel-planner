'use client';

import type { Theme, PublishableTrip } from '@/modules/community/types';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { EyeOffIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { surface } from '@/shared/components/Surface';
import { Button } from '@/shared/components/ui/button';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { usePublishReference } from '@/modules/community/services/community.query';

import { THEMES } from '../constants';

/**
 * UC-09-0002: publish a trip with an itinerary as a reference. The preview
 * shows exactly what goes public and what never does (FR-68, NFR-04).
 */
export function PublishDialog({
  open,
  trips,
  asPage,
  onPublished,
  onOpenChange,
  initialTripId,
}: {
  open: boolean;
  /** /community/publish (sitemap "Đăng chuyến đi tham khảo"). */
  asPage?: boolean;
  initialTripId?: string;
  trips: PublishableTrip[];
  onOpenChange: (o: boolean) => void;
  onPublished?: (id: string) => void;
}) {
  const S = surface(asPage);
  const publish = usePublishReference();
  const [tripId, setTripId] = useState(initialTripId ?? '');
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [themes, setThemes] = useState<Theme[]>([]);
  const [error, setError] = useState<null | {
    message: string;
    publicId?: string;
  }>(null);

  const trip = trips.find(t => t.tripId === tripId) ?? trips[0];
  const name = title || trip?.name || '';

  const close = (o: boolean) => {
    onOpenChange(o);
    if (!o) {
      setTitle('');
      setDescription('');
      setThemes([]);
      setError(null);
      setTripId('');
    }
  };

  const submit = () => {
    if (!trip) return;
    if (!name.trim())
      return setError({ message: 'Đặt tên cho chuyến đi tham khảo.' });
    publish.mutate(
      {
        themes,
        title: name.trim(),
        tripId: trip.tripId,
        description: description.trim() || undefined,
      },
      {
        onSuccess: ref => {
          toast.success(
            'Đã đăng chuyến đi tham khảo. Các thành viên của chuyến đi nhận được thông báo.'
          );
          if (onPublished) onPublished(ref.id);
          else close(false);
        },
        onError: e => {
          const err = ApiError.from(e);
          setError({
            message: err.message,
            publicId: (err.details as undefined | Record<string, string[]>)
              ?.publicId?.[0],
          });
        },
      }
    );
  };

  return (
    <S.Root open={open} onOpenChange={close}>
      <S.Content className='max-h-[92dvh] overflow-y-auto sm:max-w-2xl'>
        <S.Header>
          <S.Title>Đăng chuyến đi tham khảo</S.Title>
          <S.Description>
            Các nhóm khác xem được lịch trình và tạo chuyến đi từ đó.
          </S.Description>
        </S.Header>
        {!trip ? (
          <p className='text-sm text-muted-foreground'>
            Chưa có chuyến đi nào đã chốt lịch trình để đăng.
          </p>
        ) : (
          <div className='grid gap-5 md:grid-cols-[1fr_240px]'>
            <div className='space-y-4'>
              {trips.length > 1 && (
                <label className='block'>
                  <span className='mb-1.5 block text-sm font-semibold'>
                    Chuyến đi
                  </span>
                  <select
                    value={trip.tripId}
                    onChange={e => setTripId(e.target.value)}
                    className='h-11 w-full rounded-md border border-input bg-card px-3 text-sm'
                  >
                    {trips.map(t => (
                      <option key={t.tripId} value={t.tripId}>
                        {t.name}
                      </option>
                    ))}
                  </select>
                </label>
              )}
              <label className='block'>
                <span className='mb-1.5 block text-sm font-semibold'>
                  Tên chuyến đi tham khảo
                </span>
                <Input
                  value={name}
                  maxLength={80}
                  onChange={e => setTitle(e.target.value)}
                />
              </label>
              <label className='block'>
                <span className='mb-1.5 block text-sm font-semibold'>
                  Mô tả ngắn{' '}
                  <span className='font-normal text-muted-foreground'>
                    (không bắt buộc)
                  </span>
                </span>
                <Textarea
                  rows={3}
                  maxLength={300}
                  value={description}
                  onChange={e => setDescription(e.target.value)}
                  placeholder='Ví dụ: hợp người lớn tuổi, ít leo bậc, nhiều chỗ nghỉ'
                />
              </label>
              <fieldset>
                <legend className='mb-1.5 text-sm font-semibold'>Chủ đề</legend>
                <div className='flex flex-wrap gap-2'>
                  {THEMES.map(t => {
                    const on = themes.includes(t.value);
                    return (
                      <button
                        key={t.value}
                        type='button'
                        aria-pressed={on}
                        onClick={() =>
                          setThemes(
                            on
                              ? themes.filter(x => x !== t.value)
                              : [...themes, t.value]
                          )
                        }
                        className={cn(
                          'h-9 rounded-full border px-3.5 text-sm font-semibold',
                          on
                            ? 'border-primary bg-primary-tint-soft text-primary'
                            : 'border-input bg-card'
                        )}
                      >
                        {t.label}
                      </button>
                    );
                  })}
                </div>
              </fieldset>
              <p className='flex items-start gap-2 rounded-md bg-secondary p-3 text-xs text-muted-foreground'>
                <EyeOffIcon className='mt-0.5 size-4 shrink-0' />
                <span>
                  Thông tin thành viên, tin nhắn và yêu cầu cá nhân của nhóm sẽ
                  không được đăng. Nếu nhóm sửa lịch trình sau này, bản đã đăng
                  vẫn giữ nguyên. Tìm hiểu thêm trong{' '}
                  <LegalLink doc='terms' section='cong-dong' />.
                </span>
              </p>
            </div>
            <section
              aria-label='Xem trước'
              className='rounded-lg border bg-background p-3'
            >
              <p className='mb-2 text-xs font-bold tracking-[0.06em] text-muted-foreground uppercase'>
                Xem trước · {trip.dayCount} ngày
              </p>
              <ol className='max-h-80 space-y-1.5 overflow-y-auto text-sm'>
                {trip.stops.map((s, i) => (
                  <li key={i} className='flex gap-2'>
                    <span className='tnum w-16 shrink-0 text-xs text-muted-foreground'>
                      N{s.day} · {s.time}
                    </span>
                    <span className='font-medium'>{s.name}</span>
                  </li>
                ))}
              </ol>
            </section>
          </div>
        )}
        {error && (
          <FormAlert>
            {error.message}{' '}
            {error.publicId && (
              <Link
                className='font-bold underline'
                href={ROUTES.REFERENCE_TRIP(error.publicId)}
              >
                Xem bản đang công khai
              </Link>
            )}
          </FormAlert>
        )}
        <S.Footer>
          <Button variant='outline' onClick={() => close(false)}>
            Hủy
          </Button>
          <Button onClick={submit} disabled={!trip || publish.isPending}>
            {publish.isPending ? 'Đang đăng…' : 'Đăng chuyến đi tham khảo'}
          </Button>
        </S.Footer>
      </S.Content>
    </S.Root>
  );
}
