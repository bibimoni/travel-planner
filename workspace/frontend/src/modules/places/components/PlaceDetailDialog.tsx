'use client';

import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { PlaceDetail } from './PlaceDetail';

/** Place detail in a dialog, from a list or a plan (UC-06-0002 returns to where it came from). */
export function PlaceDetailDialog({
  tripId,
  placeId,
  onClose,
  readOnly,
}: {
  tripId?: string;
  readOnly?: boolean;
  onClose: () => void;
  placeId: null | string;
}) {
  return (
    <Dialog open={!!placeId} onOpenChange={o => !o && onClose()}>
      <DialogContent className='max-h-[92dvh] gap-0 overflow-y-auto p-0 sm:max-w-lg'>
        <DialogTitle className='sr-only'>Chi tiết địa điểm</DialogTitle>
        <DialogDescription className='sr-only'>
          Thông tin, nguồn dữ liệu và lựa chọn cho chuyến đi
        </DialogDescription>
        {placeId && (
          <PlaceDetail tripId={tripId} placeId={placeId} readOnly={readOnly} />
        )}
      </DialogContent>
    </Dialog>
  );
}
