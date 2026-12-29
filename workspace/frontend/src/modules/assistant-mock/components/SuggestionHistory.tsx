'use client';

import Link from 'next/link';
import { ChevronRightIcon } from 'lucide-react';
import { useQuery, keepPreviousData } from '@tanstack/react-query';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { formatDm, formatVnd, formatTime } from '@/shared/lib/format';

import { assistantApi } from '../services/assistant.api';

/**
 * My earlier gợi ý of this chuyến đi, newest first, each one opening and closing
 * (UC-07-0001 10.2). `shown` are the plans of the latest result, still on screen above.
 */
export function SuggestionHistory({
  shown,
  tripId,
}: {
  tripId: string;
  shown: string[];
}) {
  const history = useQuery({
    // The system can suggest again for the nhóm while this is closed.
    staleTime: 0,
    placeholderData: keepPreviousData,
    // A new result moves the one before it into history.
    queryKey: ['trips', tripId, 'suggestion-history', ...shown],
    queryFn: async () => (await assistantApi.history(tripId)).runs,
  });
  const earlier = history.data?.filter(
    run => !run.plans.every(plan => shown.includes(plan.id))
  );

  if (history.isError && !history.data)
    return (
      <FormAlert>
        Chưa tải được lịch sử gợi ý.{' '}
        <button
          className='font-bold underline'
          onClick={() => void history.refetch()}
        >
          Tải lại
        </button>
      </FormAlert>
    );
  if (!earlier?.length) return null;

  return (
    <section className='space-y-2' aria-label='Lịch sử phương án đã gợi ý'>
      <h3 className='font-bold'>Lịch sử phương án đã gợi ý</h3>
      <p className='text-xs text-muted-foreground'>
        Chỉ bạn thấy các lần gợi ý của mình. Cả nhóm thấy các lần hệ thống gợi ý
        lại.
      </p>
      {earlier.map(run => (
        <details
          key={run.requestId}
          className='group rounded-md border bg-card'
          open={run.forGroup && !run.plans.every(plan => plan.invalidated)}
        >
          <summary className='flex cursor-pointer items-center gap-2 p-3 text-sm font-semibold'>
            <ChevronRightIcon
              aria-hidden
              className='size-4 transition-transform group-open:rotate-90'
            />
            Lúc {formatTime(run.createdAt)} ngày{' '}
            {formatDm(new Date(run.createdAt))} · {run.plans.length} phương án
            {run.forGroup && ' · Gợi ý lại cho cả nhóm'}
            {run.plans.every(plan => plan.invalidated) && ' · Mất hiệu lực'}
          </summary>
          <ul className='space-y-2 border-t p-3'>
            {run.plans.map((plan, i) => (
              <li
                key={plan.id}
                className='flex flex-wrap items-center justify-between gap-2'
              >
                <div className='min-w-0'>
                  <p className='text-sm font-bold'>
                    {plan.title || `Phương án ${i + 1}`}
                    {plan.status === 'kept' && (
                      <span className='ml-2 text-xs font-semibold text-primary'>
                        Đã giữ
                      </span>
                    )}
                  </p>
                  <p className='tnum text-xs text-muted-foreground'>
                    {plan.days.length} ngày ·{' '}
                    {plan.days.reduce((sum, day) => sum + day.items.length, 0)}{' '}
                    điểm · khoảng {formatVnd(plan.totalCostVnd)}
                  </p>
                </div>
                <Button asChild size='sm' variant='outline'>
                  <Link href={ROUTES.TRIPS.PLAN(tripId, plan.id)}>
                    Xem chi tiết
                  </Link>
                </Button>
              </li>
            ))}
          </ul>
        </details>
      ))}
    </section>
  );
}
