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
    <section data-tour='steps' className='bg-secondary/60 py-12'>
      <div className='container-app'>
        <div className='mb-8 flex flex-wrap items-end justify-between gap-4'>
          <div>
            <p className='mb-1 text-xs font-bold tracking-[0.05em] text-kinetic-text uppercase'>
              Bắt đầu
            </p>
            <h2 className='text-[28px] font-bold tracking-[-0.03em]'>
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
        <ol className='grid gap-4 md:grid-cols-5'>
          <li
            className={cn(
              'rounded-lg border bg-card p-4 shadow-card',
              preferencesDone && 'border-primary-tint'
            )}
          >
            <Marker n={1} state={preferencesDone ? 'done' : 'todo'} />
            <p className='mt-3 text-[11px] font-bold tracking-[0.05em] text-primary uppercase'>
              {preferencesDone ? 'Đã xong' : 'Nên làm trước'}
            </p>
            <p className='font-bold'>Thiết lập sở thích</p>
            <p className='text-sm text-muted-foreground'>
              Dùng để điền sẵn khi bạn khai báo cho chuyến đi.
            </p>
            <Link
              className='mt-2 inline-block text-sm font-bold text-primary underline'
              href={
                preferencesDone
                  ? ROUTES.PROFILE.PREFERENCES
                  : ROUTES.ONBOARDING.STEP(1)
              }
            >
              {preferencesDone ? 'Xem lại' : 'Thiết lập'}
            </Link>
          </li>
          <li className='rounded-lg border-2 border-kinetic bg-card p-4 shadow-card'>
            <Marker n={2} state='now' />
            <p className='mt-3 text-[11px] font-bold tracking-[0.05em] text-kinetic-text uppercase'>
              Làm ngay
            </p>
            <p className='font-bold'>Tạo chuyến đi</p>
            <p className='text-sm text-muted-foreground'>
              Điền nốt câu ở phía trên. Bạn sẽ là Trưởng nhóm.
            </p>
          </li>
          {AFTER_CREATE.map(([title, text], i) => (
            <li key={title} className='rounded-lg border bg-card p-4'>
              <Marker n={i + 3} state='todo' />
              <p className='mt-3 text-[11px] font-bold tracking-[0.05em] text-subtle-foreground uppercase'>
                Sau khi tạo
              </p>
              <p className='font-bold'>{title}</p>
              <p className='text-sm text-muted-foreground'>{text}</p>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

function Marker({ n, state }: { n: number; state: 'now' | 'done' | 'todo' }) {
  return (
    <span
      className={cn(
        'grid size-9 place-items-center rounded-full border-2 text-sm font-bold',
        state === 'done' && 'border-primary bg-primary text-white',
        state === 'now' && 'border-kinetic bg-kinetic text-white',
        state === 'todo' && 'border-primary-tint bg-card text-primary'
      )}
    >
      {state === 'done' ? <CheckIcon className='size-4' /> : n}
    </span>
  );
}
