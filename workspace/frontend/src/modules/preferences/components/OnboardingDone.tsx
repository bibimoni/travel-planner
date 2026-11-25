import Link from 'next/link';
import { CheckIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { PREFERENCE_QUESTIONS } from '@/modules/preferences/constants';

import { OnboardingShell } from './OnboardingShell';

/** Frame onb-done. */
export function OnboardingDone() {
  const total = PREFERENCE_QUESTIONS.length;
  return (
    <OnboardingShell total={total} step={total + 1}>
      <div className='mx-auto flex max-w-md flex-col items-center pt-10 text-center'>
        <span className='mb-6 grid size-[72px] place-items-center rounded-full bg-primary-tint text-primary'>
          <CheckIcon className='size-8' />
        </span>
        <h1 className='text-[32px] font-bold tracking-[-0.03em]'>
          Đã lưu sở thích
        </h1>
        <p className='mt-2 mb-8 text-muted-foreground'>
          Khi bạn tạo hoặc tham gia chuyến đi, HarmoTrek sẽ điền sẵn các thông
          tin này để bạn xác nhận lại.
        </p>
        <div className='flex w-full flex-col gap-3'>
          <Button asChild size='xl' variant='kinetic'>
            <Link href={`${ROUTES.DASHBOARD}?create=1`}>
              Tạo chuyến đi đầu tiên
            </Link>
          </Button>
          <Button asChild size='xl' variant='outline'>
            <Link href={ROUTES.DASHBOARD}>Vào trang của tôi</Link>
          </Button>
        </div>
        <p className='mt-4 text-[13px] text-muted-foreground'>
          Bạn có thể đổi sở thích bất cứ lúc nào trong Hồ sơ.
        </p>
      </div>
    </OnboardingShell>
  );
}
