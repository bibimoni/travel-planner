'use client';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { FormAlert } from '@/shared/components/FormAlert';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { useFinalizePlan } from '@/modules/plans/services/plans.query';

/** UC-07-0006: only Trưởng nhóm; the plan is re-checked and becomes the effective itinerary. */
export function FinalizePlanDialog({
  plan,
  tripId,
  onClose,
  checking,
  invalidPlaces = [],
}: {
  tripId: string;
  /** The places are still being checked. */
  checking?: boolean;
  onClose: () => void;
  /** Places that stopped operating: the plan cannot be chốt with them. */
  invalidPlaces?: string[];
  plan: null | { id: string; name: string; summary: string };
}) {
  const fin = useFinalizePlan(tripId);
  const [error, setError] = useState<null | ApiError>(null);
  const close = () => {
    onClose();
    setError(null);
  };
  return (
    <ConfirmDialog
      open={!!plan}
      pending={fin.isPending}
      confirmLabel='Chốt phương án'
      title={`Chốt “${plan?.name}”?`}
      onOpenChange={o => !o && close()}
      confirmDisabled={checking || invalidPlaces.length > 0}
      onConfirm={() =>
        fin.mutate(plan!.id, {
          onError: e => setError(ApiError.from(e)),
          onSuccess: () => {
            toast.success('Đã chốt phương án. Cả nhóm nhận được thông báo.');
            close();
          },
        })
      }
    >
      <p className='tnum'>{plan?.summary}</p>
      <p>
        Phương án được kiểm tra lại theo dữ liệu hiện tại, rồi trở thành lịch
        trình đang có hiệu lực. Chuyến đi theo ngày của phương án và tự bắt đầu
        vào ngày đầu tiên. Các phương án khác vẫn được giữ.
      </p>
      {checking && <p role='status'>Đang kiểm tra các địa điểm…</p>}
      {invalidPlaces.length > 0 && (
        <FormAlert className='mt-3'>
          Chưa chốt được: {invalidPlaces.join(', ')} đã ngừng hoạt động. Hãy gợi
          ý phương án mới.
        </FormAlert>
      )}
      {error && invalidPlaces.length === 0 && (
        <FormAlert className='mt-3'>
          {error.message}{' '}
          {error.is('TRIP_ALREADY_FINALIZED') && (
            <Link
              className='font-bold underline'
              href={ROUTES.TRIPS.LIVE(tripId)}
            >
              Xem lịch trình
            </Link>
          )}
        </FormAlert>
      )}
    </ConfirmDialog>
  );
}
