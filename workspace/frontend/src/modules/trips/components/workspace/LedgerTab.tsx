'use client';

import { formatVnd } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { useLedgerSummary } from '@/modules/trips/services/trips.query';

/** Tab "Chi tiêu": a summary only; the full ledger (UC-11) is group 09. */
export function LedgerTab({ tripId }: { tripId: string }) {
  const { data, isError, refetch, isPending } = useLedgerSummary(tripId);
  if (isPending) return <Skeleton className='h-48 w-full' />;
  if (isError) {
    return (
      <p className='text-sm'>
        Chưa tải được sổ chi tiêu.{' '}
        <button
          onClick={() => refetch()}
          className='font-bold text-primary underline'
        >
          Tải lại
        </button>
      </p>
    );
  }

  return (
    <div className='space-y-4'>
      <section className='rounded-lg border bg-card p-4 shadow-card'>
        <p className='text-xs text-muted-foreground'>
          Quỹ nhóm{data.fundHolder ? ` (${data.fundHolder.fullName} giữ)` : ''}
        </p>
        <p className='tnum text-2xl font-bold'>{formatVnd(data.fundBalance)}</p>
        <dl className='mt-3 divide-y text-sm'>
          <div className='flex justify-between py-2'>
            <dt className='text-muted-foreground'>Đã góp</dt>
            <dd className='tnum font-semibold'>
              {data.contributedCount}/{data.memberCount} người
            </dd>
          </div>
          <div className='flex justify-between py-2'>
            <dt className='text-muted-foreground'>Khoản chi đã ghi</dt>
            <dd className='tnum font-semibold'>
              {data.expenseCount} · {formatVnd(data.expenseTotal)}
            </dd>
          </div>
        </dl>
      </section>
      <p className='text-sm text-muted-foreground'>
        Có thể ghi chi tiêu ngay từ lúc lên kế hoạch, ví dụ tiền đặt cọc vé.
      </p>
      {/* The ledger itself ships with group 09 (UC-11-0010). */}
      <Button disabled title='Sắp có' variant='outline' className='w-full'>
        Mở sổ chi tiêu
      </Button>
    </div>
  );
}
