import Link from 'next/link';
import { CheckIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';

type GettingStartedProps = {
  /** Preferences saved at least once. */
  preferencesDone: boolean;
};

const AFTER_CREATE = [
  ['Mời bạn bè', 'Gửi liên kết hoặc mã QR, bạn bè không cần cài ứng dụng.'],
  [
    'Mỗi người khai báo',
    'Ngân sách, sở thích, giới hạn. Phần riêng tư chỉ người khai báo thấy.',
  ],
  [
    'Chốt phương án',
    'HarmoTrek gợi ý phương án hợp ý cả nhóm, Trưởng nhóm chốt lịch trình.',
  ],
];

/** "Từ ý tưởng đến lịch trình chung": the five steps for a new account (frame home-new). */
export function GettingStarted({ preferencesDone }: GettingStartedProps) {
  const done = preferencesDone ? 1 : 0;
  const total = 5;
  return (
    <section
      data-tour='steps'
      className='bg-[linear-gradient(180deg,#E3F3FD_0%,#F8FAFC_100%)] py-12'
    >
      <div className='container-app'>
        <div className='mb-8 flex flex-wrap items-end justify-between gap-4'>
          <div>
            <h2 className='text-[28px] leading-tight font-bold tracking-[-0.03em]'>
              Từ ý tưởng đến lịch trình chung
            </h2>
            <p className='text-muted-foreground'>
              Làm theo từng bước dưới đây. Bước nào xong, HarmoTrek sẽ đánh dấu.
            </p>
          </div>
          <div className='w-44'>
            <p className='tnum mb-1.5 text-xs font-semibold'>
              Đã xong {done}/{total} bước
            </p>
            <div className='h-1.5 rounded-full bg-border'>
              <div
                style={{ width: `${(done / total) * 100}%` }}
                className='h-full rounded-full bg-primary transition-[width]'
              />
            </div>
          </div>
        </div>
        <ol className='grid gap-3 lg:grid-cols-5 lg:gap-4'>
          <Step
            n={1}
            title='Thiết lập sở thích'
            state={preferencesDone ? 'done' : 'todo'}
            when={preferencesDone ? 'Đã xong' : 'Nên làm trước'}
            text='Dùng để điền sẵn khi bạn khai báo cho chuyến đi.'
          >
            <Link
              href={
                preferencesDone
                  ? ROUTES.PROFILE.PREFERENCES
                  : ROUTES.ONBOARDING.STEP(1)
              }
              className='inline-flex min-h-11 items-center rounded-sm text-sm font-bold text-primary underline outline-none focus-visible:ring-2 focus-visible:ring-primary'
            >
              {preferencesDone ? 'Xem lại' : 'Thiết lập'}
            </Link>
          </Step>
          <Step
            n={2}
            state='now'
            when='Làm ngay'
            title='Tạo chuyến đi'
            text='Nhập điểm đến ở ô phía trên, bạn sẽ là Trưởng nhóm.'
          />
          {AFTER_CREATE.map(([title, text], i) => (
            <Step
              n={i + 3}
              key={title}
              text={text!}
              state='todo'
              title={title!}
              when='Sau khi tạo'
            />
          ))}
        </ol>
      </div>
    </section>
  );
}

type StepState = 'now' | 'done' | 'todo';

/** Marker beside the text on phones, above it once the steps sit in a row. */
function Step({
  n,
  when,
  text,
  title,
  state,
  children,
}: {
  n: number;
  when: string;
  text: string;
  title: string;
  state: StepState;
  children?: React.ReactNode;
}) {
  return (
    <li
      className={cn(
        'flex gap-4 rounded-xl border bg-card p-4 shadow-card lg:flex-col lg:gap-3',
        state === 'now' && 'border-2 border-kinetic bg-[#FFF7F2]'
      )}
    >
      <Marker n={n} state={state} />
      <div className='min-w-0'>
        <p className='font-bold'>{title}</p>
        <p
          className={cn(
            'text-xs font-semibold',
            state === 'now' ? 'text-kinetic-text' : 'text-muted-foreground'
          )}
        >
          {when}
        </p>
        <p className='mt-1 text-sm text-muted-foreground'>{text}</p>
        {children}
      </div>
    </li>
  );
}

function Marker({ n, state }: { n: number; state: StepState }) {
  return (
    <span
      className={cn(
        'grid size-9 shrink-0 place-items-center rounded-full border-2 text-sm font-bold',
        state === 'done' && 'border-primary bg-primary text-white',
        state === 'now' && 'border-kinetic-hover bg-kinetic-hover text-white',
        state === 'todo' &&
          'border-primary-tint bg-primary-tint text-primary-hover'
      )}
    >
      {state === 'done' ? <CheckIcon className='size-4' /> : n}
    </span>
  );
}
