'use client';

import type { ReferenceTripCard } from '@/modules/community/types';

import { formatVnd } from '@/shared/lib/format';
import { Reveal } from '@/shared/components/Reveal';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { ContentCard } from '@/shared/components/ContentCard';
import { useReferenceTrips } from '@/modules/home/services/home.query';

/**
 * "Chưa có ý tưởng? Bắt đầu từ chuyến đi tham khảo". UC-09-0005 will copy the
 * whole itinerary; until the community module exists this starts a new trip
 * with the reference trip's title.
 */
export function ReferenceTrips({
  onUse,
}: {
  onUse: (trip: ReferenceTripCard) => void;
}) {
  const { data, isPending } = useReferenceTrips();

  return (
    <section data-tour='reference' className='container-app py-12'>
      <h2 className='text-[28px] font-bold tracking-[-0.03em]'>
        Chưa có ý tưởng? Bắt đầu từ chuyến đi tham khảo
      </h2>
      <p className='mb-6 max-w-2xl text-muted-foreground'>
        Lịch trình thật do các nhóm đã đi chia sẻ. Tạo chuyến đi từ lịch trình
        đó rồi chỉnh lại cho nhóm bạn.
      </p>
      <div className='grid gap-5 sm:grid-cols-2 lg:grid-cols-3'>
        {isPending
          ? [0, 1, 2].map(i => <Skeleton key={i} className='h-72' />)
          : data?.map((t, i) => (
              <Reveal index={i} key={t.id}>
                <ContentCard
                  interactive
                  title={t.title}
                  image={t.coverUrl}
                  imageAlt={t.title}
                  eyebrow={t.durationLabel}
                  badge={<Badge variant='overlay'>Tham khảo</Badge>}
                  note={`${t.stopCount} điểm · ~${formatVnd(t.costPerPerson)}/người${t.walkingKm ? ` · đi bộ ${t.walkingKm} km` : ''}`}
                  actions={
                    <Button
                      size='sm'
                      variant='outline'
                      onClick={() => onUse(t)}
                    >
                      Tạo chuyến đi từ lịch trình này
                    </Button>
                  }
                />
              </Reveal>
            ))}
      </div>
    </section>
  );
}
