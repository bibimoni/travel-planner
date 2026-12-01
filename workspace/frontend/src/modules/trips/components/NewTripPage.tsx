'use client';

import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { PageHero } from '@/shared/components/PageHero';

import { CreateTripDialog } from './CreateTripDialog';

/** /trips/new (sitemap "Tạo chuyến đi", UC-05-0002). ?name= / ?description= prefill it. */
export function NewTripPage() {
  const router = useRouter();
  const sp = useSearchParams();
  return (
    <div className='pb-16'>
      <PageHero
        eyebrow='Chuyến đi'
        title='Tạo chuyến đi'
        description='Đặt tên, mô tả và mời bạn bè. Ngày đi và lịch trình chọn sau cùng cả nhóm.'
      >
        <div className='mx-auto max-w-2xl'>
          <CreateTripDialog
            open
            asPage
            defaults={{
              name: sp.get('name') ?? undefined,
              description: sp.get('description') ?? undefined,
            }}
            onOpenChange={() =>
              window.history.length > 1
                ? router.back()
                : router.push(ROUTES.TRIPS.LIST)
            }
          />
        </div>
      </PageHero>
    </div>
  );
}
