'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { EMPTY_PREFERENCES } from '@/modules/preferences/constants';
import { PREFERENCE_QUESTIONS } from '@/modules/preferences/constants';
import { useSavePreferences } from '@/modules/preferences/services/preferences.query';

import { QuestionField } from './QuestionField';
import { OnboardingShell } from './OnboardingShell';
import { useOnboarding } from './OnboardingProvider';

const TOTAL = PREFERENCE_QUESTIONS.length;

const nextHref = (step: number) =>
  step >= TOTAL ? ROUTES.ONBOARDING.REVIEW : ROUTES.ONBOARDING.STEP(step + 1);

/** Frames onb-q1 … onb-q6: one question per page. */
export function OnboardingQuestion({ step }: { step: number }) {
  const router = useRouter();
  const { draft, setDraft, clearDraft } = useOnboarding();
  const save = useSavePreferences();
  const question = PREFERENCE_QUESTIONS[step - 1];

  if (!question) {
    router.replace(ROUTES.ONBOARDING.STEP(1));
    return null;
  }

  // "Bỏ qua" clears this answer and moves on; the review shows "Đã bỏ qua".
  const skip = () => {
    setDraft({ ...draft, [question.key]: EMPTY_PREFERENCES[question.key] });
    router.push(nextHref(step));
  };

  const skipAll = () =>
    save.mutate(EMPTY_PREFERENCES, {
      onSuccess: () => {
        clearDraft();
        router.push(ROUTES.DASHBOARD);
      },
    });

  return (
    <OnboardingShell
      step={step}
      total={TOTAL}
      footer={
        <>
          {step === 1 ? (
            <Button
              size='lg'
              variant='outline'
              onClick={skipAll}
              disabled={save.isPending}
            >
              Bỏ qua tất cả
            </Button>
          ) : (
            <Button asChild size='lg' variant='outline'>
              <Link href={ROUTES.ONBOARDING.STEP(step - 1)}>Quay lại</Link>
            </Button>
          )}
          <Button asChild size='lg' className='min-w-44'>
            <Link href={nextHref(step)}>
              {step === TOTAL ? 'Xem lại' : 'Tiếp tục'}
            </Link>
          </Button>
        </>
      }
    >
      <div className='mb-6 flex items-start justify-between gap-4'>
        <div>
          <p className='mb-1.5 text-sm font-bold text-primary'>
            Câu {step}/{TOTAL}
          </p>
          <h1 className='text-[28px] leading-tight font-bold tracking-[-0.03em] md:text-[34px]'>
            {question.title}
          </h1>
          <p className='mt-1.5 text-muted-foreground'>{question.subtitle}</p>
        </div>
        <Button
          size='sm'
          onClick={skip}
          variant='ghost'
          className='shrink-0 text-muted-foreground'
        >
          Bỏ qua câu này
        </Button>
      </div>
      <QuestionField value={draft} question={question} onChange={setDraft} />
    </OnboardingShell>
  );
}
