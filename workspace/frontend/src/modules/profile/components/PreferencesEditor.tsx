'use client';

import type { TravelPreferences } from '@/modules/preferences/types';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { LockIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { formatRelative } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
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
    <div className='grid gap-6 lg:grid-cols-[1fr_300px]'>
      <div className='min-w-0 space-y-8'>
        <header className='rounded-lg border bg-card p-5 shadow-card'>
          <h1 className='text-[28px] font-bold tracking-[-0.03em]'>
            Sở thích du lịch của bạn
          </h1>
          <p className='mt-1 text-muted-foreground'>
            Chọn những gì bạn thích, có thể bỏ qua câu bất kỳ. Khi bạn khai báo
            cho một chuyến đi, HarmoTrek sẽ điền sẵn từ đây để bạn xác nhận lại.
          </p>
          <div className='mt-4 flex items-center gap-3'>
            <div className='h-2 max-w-48 flex-1 overflow-hidden rounded-full bg-secondary'>
              <div
                className='h-full rounded-full bg-brand transition-[width] duration-500'
                style={{
                  width: `${(answered / PREFERENCE_QUESTIONS.length) * 100}%`,
                }}
              />
            </div>
            <span className='tnum text-sm font-semibold'>
              {answered}/{PREFERENCE_QUESTIONS.length} câu
            </span>
            {saved.data.updatedAt && (
              <span className='ml-auto text-xs text-subtle-foreground'>
                Cập nhật {formatRelative(saved.data.updatedAt)}
              </span>
            )}
          </div>
        </header>

        {!user.onboarded && (
          <FormAlert tone='info'>
            Bạn chưa thiết lập sở thích lần đầu.{' '}
            <Link
              className='font-bold underline'
              href={ROUTES.ONBOARDING.STEP(1)}
            >
              Trả lời từng câu hỏi
            </Link>
          </FormAlert>
        )}

        {PREFERENCE_QUESTIONS.map(q => (
          <section key={q.key} aria-labelledby={`q-${q.key}`}>
            <div className='mb-3 flex items-baseline justify-between gap-3'>
              <h2
                id={`q-${q.key}`}
                className='text-xl font-bold tracking-[-0.01em]'
              >
                {q.title}
              </h2>
              {q.kind === 'multi' && (
                <span className='text-sm text-muted-foreground'>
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

        <div
          className={cn(
            'sticky bottom-0 -mx-4 flex items-center gap-3 border-t bg-background/95 px-4 py-3 md:mx-0 md:rounded-lg md:border md:px-4',
            dirty && 'shadow-card'
          )}
        >
          <Button
            size='lg'
            onClick={onSave}
            disabled={!dirty || save.isPending}
          >
            {save.isPending ? 'Đang lưu…' : 'Lưu sở thích'}
          </Button>
          <Button
            size='lg'
            variant='outline'
            disabled={!dirty}
            onClick={() => setEdited(null)}
          >
            Để sau
          </Button>
          <p className='hidden flex-1 text-right text-[13px] text-muted-foreground sm:block'>
            {dirty
              ? 'Bạn có thay đổi chưa lưu.'
              : 'Thay đổi ở đây không ảnh hưởng tới yêu cầu cá nhân bạn đã xác nhận trong các chuyến đi hiện có.'}
          </p>
        </div>
        {save.isError && (
          <FormAlert>
            Chưa lưu được. Các lựa chọn của bạn vẫn còn, bấm Lưu để thử lại.
          </FormAlert>
        )}
      </div>

      <aside className='space-y-4 lg:sticky lg:top-[84px] lg:self-start'>
        <div className='rounded-lg border bg-card p-5 shadow-card'>
          <p className='text-xs text-muted-foreground'>Tóm tắt sở thích</p>
          <p className='mb-2 text-xl font-bold tracking-[-0.01em]'>
            {summaryTitle(axes)}
          </p>
          <RadarChart axes={axes} />
          <dl className='mt-3 divide-y text-sm'>
            {[
              ['Món ưu tiên', summarize(value, 'foods')],
              ['Nhịp độ', summarize(value, 'pace')],
              ['Đi bộ tối đa', summarize(value, 'walking')],
              ['Tránh', summarize(value, 'avoid')],
            ].map(([k, v]) => (
              <div key={k} className='flex justify-between gap-3 py-2'>
                <dt className='text-muted-foreground'>{k}</dt>
                <dd className='text-right font-semibold'>{v ?? '—'}</dd>
              </div>
            ))}
          </dl>
        </div>
        <p className='flex gap-2 rounded-md border border-dashed border-private/40 bg-private-tint p-3 text-[13px] text-private'>
          <LockIcon className='mt-0.5 size-4 shrink-0' />
          Sở thích chỉ mình bạn xem được. Ở mỗi chuyến đi, bạn tự chọn chia sẻ
          thông tin nào với nhóm, ví dụ có thể giữ kín ngân sách.
        </p>
      </aside>
    </div>
  );
}
