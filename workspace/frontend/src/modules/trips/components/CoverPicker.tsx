'use client';

import { useRef, useState } from 'react';

import { Loader2Icon, ImagePlusIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { uploadsApi } from '@/modules/uploads/uploads.api';
import { checkImage, resizeImage, IMAGE_TYPES } from '@/shared/lib/image';

import { TripCover } from './TripCover';

/**
 * Optional cover photo uploaded from the user's device. Empty means the trip
 * has no cover (a plain placeholder is shown). Uploads as soon as a file is
 * picked, so saving the form only sends the URL.
 */
export function CoverPicker({
  name,
  value,
  onChange,
  disabled,
}: {
  name: string;
  disabled?: boolean;
  value: null | string;
  onChange: (url: null | string) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<null | string>(null);

  const pick = async (file?: File) => {
    if (!file) return;
    const problem = checkImage(file);
    if (problem) return setError(problem);
    setError(null);
    setBusy(true);
    try {
      const small = await resizeImage(file);
      const { url } = await uploadsApi.image(small, 'trip_cover');
      onChange(url);
    } catch (e) {
      setError(
        e instanceof ApiError
          ? e.message
          : 'Chưa tải được ảnh lên. Hãy thử lại.'
      );
    } finally {
      setBusy(false);
      if (input.current) input.current.value = '';
    }
  };

  return (
    <div className='space-y-2'>
      <input
        hidden
        type='file'
        ref={input}
        accept={IMAGE_TYPES.join(',')}
        onChange={e => pick(e.target.files?.[0])}
      />
      {value ? (
        <div className='relative aspect-[3/1] overflow-hidden rounded-lg border bg-secondary'>
          <TripCover src={value} name={name} sizes='560px' />
          <div className='absolute right-2 bottom-2 flex gap-2'>
            <Button
              size='xs'
              type='button'
              variant='outline'
              className='bg-white'
              disabled={disabled || busy}
              onClick={() => input.current?.click()}
            >
              {busy ? <Loader2Icon className='animate-spin' /> : null} Đổi ảnh
            </Button>
            <Button
              size='xs'
              type='button'
              variant='outline'
              disabled={disabled || busy}
              onClick={() => onChange(null)}
              className='bg-white text-destructive-text'
            >
              Bỏ ảnh
            </Button>
          </div>
        </div>
      ) : (
        <button
          type='button'
          disabled={disabled || busy}
          onDragOver={e => e.preventDefault()}
          onClick={() => input.current?.click()}
          onDrop={e => {
            e.preventDefault();
            pick(e.dataTransfer.files?.[0]);
          }}
          className='flex aspect-[3/1] w-full flex-col items-center justify-center gap-1.5 rounded-lg border-2 border-dashed border-input bg-card text-sm text-muted-foreground transition-colors hover:border-primary hover:text-primary disabled:opacity-60'
        >
          {busy ? (
            <Loader2Icon className='size-5 animate-spin' />
          ) : (
            <ImagePlusIcon className='size-5' />
          )}
          <span className='font-semibold'>
            {busy ? 'Đang tải ảnh lên…' : 'Tải ảnh bìa lên'}
          </span>
          <span className='text-xs'>
            JPG, PNG hoặc WebP, tối đa 10 MB · có thể để trống
          </span>
        </button>
      )}
      {error && <FormAlert>{error}</FormAlert>}
    </div>
  );
}
