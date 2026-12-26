'use client';

import type { PlaceCategory } from '@/modules/places/types';
import type { PlaceProposal, ProposalInput } from '@/modules/community/types';

import { useRef, useState, useEffect } from 'react';

import { toast } from 'sonner';
import { MapPinIcon, Loader2Icon, ImagePlusIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { Input } from '@/shared/components/ui/input';
import { surface } from '@/shared/components/Surface';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { uploadsApi } from '@/modules/uploads/uploads.api';
import { CATEGORY_LABEL } from '@/modules/places/constants';
import { checkImage, resizeImage, IMAGE_TYPES } from '@/shared/lib/image';
import { useSubmitProposal } from '@/modules/community/services/community.query';

const EMPTY: ProposalInput = {
  name: '',
  cost: '',
  note: '',
  hours: '',
  source: '',
  address: '',
  photoUrl: '',
  category: 'cafe',
  mapX: null as unknown as number,
  mapY: null as unknown as number,
};

/**
 * UC-09-0001: propose a new place (frame p5-03 for "Bổ sung đề xuất").
 * Photo and map position are required; hours, cost and source may stay empty.
 */
export function ProposalDialog({
  asPage,
  onClose,
  proposal,
}: {
  /** /explore/proposals/new and /explore/proposals/:id as pages. */
  asPage?: boolean;
  onClose: () => void;
  proposal: null | 'new' | PlaceProposal;
}) {
  const S = surface(asPage);
  const submit = useSubmitProposal();
  const editing = proposal && proposal !== 'new' ? proposal : null;
  const [v, setV] = useState<ProposalInput>(EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<null | string>(null);
  const [uploading, setUploading] = useState(false);
  const file = useRef<HTMLInputElement>(null);

  // Load the proposal being fixed, or a blank form.
  useEffect(() => {
    if (!proposal) return;
    const next = editing ? { ...EMPTY, ...editing } : EMPTY;
    const t = setTimeout(() => {
      setV(next);
      setErrors({});
      setFormError(null);
    });
    return () => clearTimeout(t);
  }, [proposal, editing]);

  const set = <K extends keyof ProposalInput>(k: K, val: ProposalInput[K]) => {
    setV(x => ({ ...x, [k]: val }));
    setErrors(e => ({ ...e, [k]: '' }));
  };

  const pickPhoto = async (f?: File) => {
    if (!f) return;
    const problem = checkImage(f);
    if (problem) return setErrors(e => ({ ...e, photoUrl: problem }));
    setUploading(true);
    try {
      const { url } = await uploadsApi.image(
        await resizeImage(f, 1400),
        'place_proposal'
      );
      set('photoUrl', url);
    } catch (e) {
      setErrors(x => ({
        ...x,
        photoUrl: e instanceof ApiError ? e.message : 'Chưa tải được ảnh lên.',
      }));
    } finally {
      setUploading(false);
    }
  };

  const send = () => {
    const local: Record<string, string> = {};
    if (!v.name.trim()) local.name = 'Nhập tên địa điểm';
    if (!v.address.trim()) local.address = 'Nhập địa chỉ';
    if (v.mapX == null) local.mapX = 'Bấm vào bản đồ để gắn vị trí';
    if (!v.photoUrl) local.photoUrl = 'Cần một ảnh bạn tự chụp';
    setErrors(local);
    if (Object.keys(local).length) return;
    submit.mutate(
      { input: v, id: editing?.id },
      {
        onSuccess: () => {
          toast.success(
            editing
              ? 'Đã gửi lại. Đề xuất quay về trạng thái chờ duyệt.'
              : 'Đã ghi nhận đề xuất. Đề xuất thường được duyệt trong 2–3 ngày.'
          );
          onClose();
        },
        onError: e => {
          const err = ApiError.from(e);
          const d = (err.details ?? {}) as Record<string, string[]>;
          setErrors(
            Object.fromEntries(Object.entries(d).map(([k, m]) => [k, m[0]!]))
          );
          setFormError(err.message);
        },
      }
    );
  };

  const field = (
    k: keyof ProposalInput,
    label: string,
    opt?: boolean,
    placeholder?: string
  ) => (
    <label className='block'>
      <span className='mb-1 block text-sm font-semibold'>
        {label}{' '}
        {opt && (
          <span className='font-normal text-muted-foreground'>(nếu biết)</span>
        )}
      </span>
      <Input
        className='h-11'
        placeholder={placeholder}
        value={String(v[k] ?? '')}
        aria-invalid={!!errors[k]}
        onChange={e => set(k, e.target.value as never)}
      />
      {errors[k] && (
        <span className='mt-1 block text-xs text-destructive-text'>
          {errors[k]}
        </span>
      )}
    </label>
  );

  return (
    <S.Root open={!!proposal} onOpenChange={o => !o && onClose()}>
      <S.Content className='max-h-[92dvh] overflow-y-auto sm:max-w-3xl'>
        <S.Header>
          <S.Title>
            {editing ? 'Bổ sung đề xuất' : 'Đề xuất địa điểm mới'}
          </S.Title>
          <S.Description>
            Đội ngũ HarmoTrek kiểm tra trước khi đưa lên bản đồ. Đề xuất chưa
            duyệt không được dùng để lập lịch.
          </S.Description>
        </S.Header>
        {editing?.reason && (
          <p className='rounded-md border border-kinetic/30 bg-kinetic-tint px-3 py-2 text-sm text-kinetic-text'>
            <strong>Đội ngũ HarmoTrek cần bạn bổ sung:</strong> {editing.reason}{' '}
            Sửa xong, đề xuất sẽ quay về trạng thái chờ duyệt.
          </p>
        )}
        <div className='grid gap-5 md:grid-cols-2'>
          <div className='space-y-3'>
            {field('name', 'Tên địa điểm')}
            <label className='block'>
              <span className='mb-1 block text-sm font-semibold'>Loại</span>
              <select
                value={v.category}
                onChange={e => set('category', e.target.value as PlaceCategory)}
                className='h-11 w-full rounded-md border border-input bg-card px-3 text-sm'
              >
                {(Object.keys(CATEGORY_LABEL) as PlaceCategory[]).map(c => (
                  <option key={c} value={c}>
                    {CATEGORY_LABEL[c]}
                  </option>
                ))}
              </select>
            </label>
            {field('address', 'Địa chỉ')}
            {field('hours', 'Giờ mở cửa', true, '7:00 – 23:00')}
            {field('cost', 'Chi phí tham khảo', true, '~45.000đ/người')}
            {field(
              'source',
              'Nguồn thông tin',
              true,
              'Tự đến quán tháng 10/2026'
            )}
            {field('note', 'Ghi chú', true)}
          </div>
          <div className='space-y-3'>
            <div>
              <span className='mb-1 block text-sm font-semibold'>
                Vị trí trên bản đồ
              </span>
              <button
                type='button'
                aria-label='Bấm để gắn vị trí'
                className={cn(
                  'relative block aspect-[4/3] w-full overflow-hidden rounded-lg border bg-card',
                  errors.mapX && 'border-destructive'
                )}
                onClick={e => {
                  const r = e.currentTarget.getBoundingClientRect();
                  set(
                    'mapX',
                    Math.round(((e.clientX - r.left) / r.width) * 100)
                  );
                  setV(x => ({
                    ...x,
                    mapY: Math.round(((e.clientY - r.top) / r.height) * 100),
                  }));
                }}
              >
                <RouteMap
                  activePin='pin'
                  className='pointer-events-none absolute inset-0 size-full'
                  pins={
                    v.mapX != null
                      ? [
                          {
                            id: 'pin',
                            label: 'Vị trí',
                            color: '#EE5A24',
                            x: (v.mapX / 100) * 320,
                            y: (v.mapY / 100) * 240,
                          },
                        ]
                      : []
                  }
                />
                <span className='absolute bottom-2 left-2 flex items-center gap-1 rounded bg-card px-2 py-1 text-xs shadow-card'>
                  <MapPinIcon className='size-3.5' />{' '}
                  {v.mapX != null
                    ? 'Bấm chỗ khác để đổi vị trí'
                    : 'Bấm để gắn vị trí'}
                </span>
              </button>
              {errors.mapX && (
                <span className='mt-1 block text-xs text-destructive-text'>
                  {errors.mapX}
                </span>
              )}
            </div>
            <div>
              <span className='mb-1 block text-sm font-semibold'>
                Ảnh địa điểm (bắt buộc)
              </span>
              <input
                hidden
                ref={file}
                type='file'
                accept={IMAGE_TYPES.join(',')}
                onChange={e => pickPhoto(e.target.files?.[0])}
              />
              <button
                type='button'
                disabled={uploading}
                onClick={() => file.current?.click()}
                className={cn(
                  'relative flex aspect-[16/9] w-full items-center justify-center overflow-hidden rounded-lg border-2 border-dashed bg-card text-sm text-muted-foreground hover:border-primary',
                  errors.photoUrl ? 'border-destructive' : 'border-input'
                )}
              >
                {v.photoUrl ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={v.photoUrl}
                    alt='Ảnh địa điểm'
                    className='absolute inset-0 size-full object-cover'
                  />
                ) : (
                  <span className='flex flex-col items-center gap-1'>
                    {uploading ? (
                      <Loader2Icon className='size-5 animate-spin' />
                    ) : (
                      <ImagePlusIcon className='size-5' />
                    )}
                    Thêm một ảnh bạn tự chụp
                  </span>
                )}
              </button>
              <p className='mt-1 text-xs text-muted-foreground'>
                Nếu địa điểm được duyệt, ảnh này sẽ là ảnh đại diện của địa
                điểm. Khi gửi, bạn đồng ý cho HarmoTrek hiển thị ảnh theo{' '}
                <LegalLink doc='terms' section='cong-dong' />.
              </p>
              {errors.photoUrl && (
                <span className='mt-1 block text-xs text-destructive-text'>
                  {errors.photoUrl}
                </span>
              )}
            </div>
          </div>
        </div>
        {formError && <FormAlert>{formError}</FormAlert>}
        <S.Footer className='items-center sm:justify-between'>
          <p className='text-xs text-muted-foreground'>
            Đề xuất thường được duyệt trong 2–3 ngày.
          </p>
          <div className='flex gap-2'>
            <Button variant='outline' onClick={onClose}>
              Hủy
            </Button>
            <Button onClick={send} disabled={submit.isPending || uploading}>
              {editing ? 'Gửi lại' : 'Gửi đề xuất'}
            </Button>
          </div>
        </S.Footer>
      </S.Content>
    </S.Root>
  );
}
