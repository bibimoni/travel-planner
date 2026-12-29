'use client';

import type { TravelPreferences } from '@/modules/preferences/types';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { LockIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { RadarChart } from '@/modules/preferences/components/RadarChart';
import { summaryAxes, summaryTitle } from '@/modules/preferences/summary';
import { QuestionField } from '@/modules/preferences/components/QuestionField';
import {
  summarize,
  PREFERENCE_QUESTIONS,
} from '@/modules/preferences/constants';
import {
  usePreferences,
  useSavePreferences,
} from '@/modules/preferences/services/preferences.query';

/** UC-02-0003 (frame prof-pref): review and update the shared preferences. */
export function PreferencesEditor() {
  const user = useCurrentUser();
  const saved = usePreferences();
  const save = useSavePreferences();
  const [edited, setEdited] = useState<null | TravelPreferences>(null);

  if (saved.isPending) return <Skeleton className='h-96 w-full' />;
  if (saved.isError) {
    return (
      <FormAlert>
        Chưa tải được sở thích.{' '}
        <button
          onClick={() => saved.refetch()}
          className='font-semibold underline'
        >
          Tải lại
        </button>
      </FormAlert>
    );
  }

  const value = edited ?? saved.data;
  const dirty = edited !== null;
  const axes = summaryAxes(value);
  const answered = PREFERENCE_QUESTIONS.filter(q =>
    summarize(value, q.key)
  ).length;

  const onSave = () =>
    save.mutate(value, {
      onSuccess: () => {
        setEdited(null);
        // UC-02-0003 step 4: say that confirmed trip declarations are untouched.
        toast.success('Đã lưu sở thích.', {
          description:
            'Yêu cầu bạn đã xác nhận trong các chuyến đi hiện có không bị ảnh hưởng.',
        });
      },
    });

  return (
    <div className='grid gap-6 xl:grid-cols-[minmax(0,1fr)_316px] xl:gap-8'>
      <div className='min-w-0'>
        {!user.onboarded && (
          <FormAlert tone='info' className='mb-6'>
            Bạn chưa thiết lập sở thích lần đầu.{' '}
            <Link
              className='font-bold underline'
              href={ROUTES.ONBOARDING.STEP(1)}
            >
              Trả lời từng câu hỏi
            </Link>
          </FormAlert>
        )}

        <div className='divide-y rounded-xl border bg-card px-5 py-2 shadow-card sm:px-6'>
          {PREFERENCE_QUESTIONS.map(q => (
            <section
              key={q.key}
              className='@container py-6'
              aria-labelledby={`q-${q.key}`}
            >
              <div className='mb-3.5 flex items-baseline justify-between gap-3'>
                <h2
                  id={`q-${q.key}`}
                  className='text-lg font-bold tracking-[-0.015em] text-foreground'
                >
                  {q.title}
                </h2>
                {q.kind === 'multi' && (
                  <span className='shrink-0 text-xs font-medium text-muted-foreground'>
                    Chọn được nhiều
                  </span>
                )}
              </div>
              <QuestionField
                question={q}
                value={value}
                density='compact'
                onChange={setEdited}
              />
            </section>
          ))}
        </div>

        <div
          className={cn(
            'sticky bottom-3 z-10 mt-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card/95 px-4 py-3 backdrop-blur-md transition-shadow',
            dirty ? 'border-primary/30 shadow-panel' : 'shadow-card'
          )}
        >
          <div className='flex items-center gap-2.5'>
            <Button
              size='default'
              onClick={onSave}
              disabled={!dirty || save.isPending}
            >
              {save.isPending ? 'Đang lưu…' : 'Lưu sở thích'}
            </Button>
            {dirty && (
              <Button
                size='default'
                variant='ghost'
                disabled={save.isPending}
                onClick={() => setEdited(null)}
              >
                Hủy thay đổi
              </Button>
            )}
          </div>
          <p className='text-xs text-muted-foreground'>
            {dirty ? (
              <span className='font-medium text-primary'>
                Có thay đổi chưa lưu
              </span>
            ) : (
              'Không ảnh hưởng tới yêu cầu đã xác nhận trong các chuyến đi hiện có.'
            )}
          </p>
        </div>
        {save.isError && (
          <FormAlert className='mt-3'>
            Chưa lưu được. Các lựa chọn của bạn vẫn còn, bấm Lưu để thử lại.
          </FormAlert>
        )}
      </div>

      <aside className='space-y-4 xl:sticky xl:top-[84px] xl:self-start'>
        <div className='rounded-xl border bg-card p-5 shadow-card'>
          <div className='mb-2 flex items-baseline justify-between gap-2'>
            <h2 className='text-lg font-bold tracking-[-0.015em]'>
              {summaryTitle(axes)}
            </h2>
            <span className='tnum shrink-0 text-xs font-medium text-muted-foreground'>
              {answered}/{PREFERENCE_QUESTIONS.length} mục
            </span>
          </div>
          <RadarChart axes={axes} />
          <dl className='mt-3 divide-y text-sm'>
            {[
              ['Món ưu tiên', summarize(value, 'foods')],
              ['Nhịp độ', summarize(value, 'pace')],
              ['Đi bộ tối đa', summarize(value, 'walking')],
              ['Tránh', summarize(value, 'avoid')],
            ].map(([k, v]) => (
              <div
                key={k}
                className='flex items-baseline justify-between gap-4 py-2.5'
              >
                <dt className='shrink-0 text-xs font-medium text-muted-foreground'>
                  {k}
                </dt>
                <dd className='tnum text-right text-[13px] font-semibold text-foreground'>
                  {v ?? '—'}
                </dd>
              </div>
            ))}
          </dl>
        </div>
        <p className='flex gap-2.5 rounded-xl border border-dashed border-private/35 bg-private-tint p-3.5 text-xs leading-relaxed text-private'>
          <LockIcon className='mt-0.5 size-4 shrink-0' />
          <span>
            Chỉ bạn xem được sở thích của mình. Khi tham gia chuyến đi, bạn tự
            quyết định chia sẻ thông tin nào với nhóm. Tìm hiểu thêm trong{' '}
            <LegalLink doc='privacy' section='ai-thay-gi' />.
          </span>
        </p>
      </aside>
    </div>
  );
}
