'use client';

import type { Trip } from '@/modules/trips/types';

import { useState } from 'react';

import { toast } from 'sonner';
import { CalendarIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { useUpdateTrip } from '@/modules/trips/services/trips.query';

/**
 * Inline start/end date editor for a trip: lets leaders/deputies set or adjust
 * dates directly where they are needed (e.g. inside Khai báo or Thông tin)
 * without opening the full trip-edit modal.
 */
export function TripDateRangeEditor({
  trip,
  onSaved,
  onCancel,
  className,
  submitLabel = 'Lưu ngày',
}: {
  trip: Trip;
  className?: string;
  submitLabel?: string;
  onSaved?: () => void;
  onCancel?: () => void;
}) {
  const update = useUpdateTrip(trip.id);
  const [startDate, setStartDate] = useState(
    trip.startDate ? trip.startDate.slice(0, 10) : ''
  );
  const [endDate, setEndDate] = useState(
    trip.endDate ? trip.endDate.slice(0, 10) : ''
  );
  const [error, setError] = useState<null | string>(null);

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!startDate) {
      setError('Chọn ngày đi.');
      return;
    }
    const resolvedEnd = endDate || startDate;
    if (resolvedEnd < startDate) {
      setError('Ngày về phải sau hoặc cùng ngày đi.');
      return;
    }
    setError(null);
    update.mutate(
      {
        startDate,
        name: trip.name,
        endDate: resolvedEnd,
        coverUrl: trip.coverUrl,
        revision: trip.revision,
        description: trip.description,
      },
      {
        onError: err => setError(ApiError.from(err).message),
        onSuccess: () => {
          toast.success('Đã cập nhật ngày chuyến đi.');
          onSaved?.();
        },
      }
    );
  };

  return (
    <form onSubmit={onSubmit} className={cn('space-y-3', className)}>
      <div className='grid grid-cols-[repeat(auto-fit,minmax(165px,1fr))] gap-3'>
        <label className='block space-y-1'>
          <span className='text-xs font-semibold text-muted-foreground'>
            Ngày đi
          </span>
          <Input
            type='date'
            value={startDate}
            onChange={e => {
              const next = e.target.value;
              setStartDate(next);
              if (endDate && next && endDate < next) setEndDate(next);
            }}
          />
        </label>
        <label className='block space-y-1'>
          <span className='text-xs font-semibold text-muted-foreground'>
            Ngày về
          </span>
          <Input
            type='date'
            value={endDate}
            min={startDate || undefined}
            onChange={e => setEndDate(e.target.value)}
          />
        </label>
      </div>
      {error && <FormAlert>{error}</FormAlert>}
      <div className='flex flex-wrap items-center gap-2'>
        <Button size='sm' type='submit' disabled={update.isPending}>
          <CalendarIcon />
          {update.isPending ? 'Đang lưu…' : submitLabel}
        </Button>
        {onCancel && (
          <Button
            size='sm'
            type='button'
            variant='ghost'
            onClick={onCancel}
            disabled={update.isPending}
          >
            Hủy
          </Button>
        )}
      </div>
    </form>
  );
}
