'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { LegalLink } from '@/shared/components/LegalLink';
import { useSavePreferences } from '@/modules/preferences/services/preferences.query';
import {
  summarize,
  PREFERENCE_QUESTIONS,
} from '@/modules/preferences/constants';

import { OnboardingShell } from './OnboardingShell';
import { useOnboarding } from './OnboardingProvider';

const TOTAL = PREFERENCE_QUESTIONS.length;

/** Frame onb-review: check every answer, edit any, then save. */
export function OnboardingReview() {
  const router = useRouter();
  const { draft, clearDraft } = useOnboarding();
  const save = useSavePreferences();

  const onSave = () =>
    save.mutate(draft, {
      onSuccess: () => {
        clearDraft();
        router.push(ROUTES.ONBOARDING.DONE);
      },
    });

  return (
    <OnboardingShell
      total={TOTAL}
      step={TOTAL + 1}
      footer={
        <>
          <Button asChild size='lg' variant='outline'>
            <Link href={ROUTES.ONBOARDING.STEP(TOTAL)}>Quay lại</Link>
          </Button>
          <Button
            size='lg'
            onClick={onSave}
            className='min-w-44'
            disabled={save.isPending}
          >
            {save.isPending ? 'Đang lưu…' : 'Lưu sở thích'}
          </Button>
        </>
      }
    >
      <p className='mb-1.5 text-sm font-bold text-primary'>Bước cuối</p>
      <h1 className='text-[28px] leading-tight font-bold tracking-[-0.03em] md:text-[34px]'>
        Xem lại sở thích của bạn
      </h1>
      <p className='mt-1.5 mb-6 max-w-xl text-muted-foreground'>
        Bạn có thể sửa bất kỳ mục nào. Chỉ bạn xem được sở thích của mình;
        HarmoTrek dùng chúng để điền sẵn khi bạn khai báo cho từng chuyến đi.
        Tìm hiểu thêm trong <LegalLink doc='privacy' section='ai-thay-gi' />.
      </p>
      <dl className='max-w-2xl divide-y overflow-hidden rounded-lg border bg-card shadow-card'>
        {PREFERENCE_QUESTIONS.map((q, i) => {
          const value = summarize(draft, q.key);
          return (
            <div
              key={q.key}
              className='grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1 px-5 py-4 sm:grid-cols-[160px_1fr_auto]'
            >
              <dt className='text-sm text-muted-foreground'>{q.shortTitle}</dt>
              <dd
                className={
                  value
                    ? 'col-span-2 font-semibold sm:col-span-1'
                    : 'col-span-2 text-subtle-foreground italic sm:col-span-1'
                }
              >
                {value ?? 'Đã bỏ qua'}
              </dd>
              <Link
                href={ROUTES.ONBOARDING.STEP(i + 1)}
                className='col-start-2 row-start-1 text-sm font-bold text-primary hover:underline sm:col-start-3'
              >
                Sửa
              </Link>
            </div>
          );
        })}
      </dl>
    </OnboardingShell>
  );
}
