'use client';

import { useState } from 'react';

import { useRouter } from 'next/navigation';
import { ArrowRightIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';

const SUGGESTIONS = [
  'Tối thứ 7 ở phố đi bộ',
  'Ăn uống một ngày ở phố cổ',
  'Tham quan quanh Hồ Gươm',
];

/** Hero search on the landing: the idea is kept and used after sign-up. */
export function HeroSearch() {
  const router = useRouter();
  const [idea, setIdea] = useState('');

  const start = (value = idea) => {
    if (value.trim()) sessionStorage.setItem('harmotrek.idea', value.trim());
    router.push(
      `${ROUTES.AUTH.SIGNUP}?next=${encodeURIComponent(ROUTES.DASHBOARD)}`
    );
  };

  return (
    <div className='w-full max-w-[980px]'>
      <form
        onSubmit={e => {
          e.preventDefault();
          start();
        }}
        className='flex flex-col gap-2 rounded-lg bg-card p-2 text-foreground md:flex-row md:items-center'
      >
        <label className='flex flex-1 flex-col px-4 py-1.5'>
          <span className='text-xs font-semibold text-muted-foreground'>
            Bạn muốn đi đâu, làm gì?
          </span>
          <input
            value={idea}
            onChange={e => setIdea(e.target.value)}
            placeholder='Dạo phố đi bộ tối thứ 7, ăn bún chả…'
            className='bg-transparent text-base outline-none placeholder:text-subtle-foreground'
          />
        </label>
        <div className='hidden h-10 w-px bg-border md:block' />
        <div className='hidden flex-col px-4 md:flex'>
          <span className='text-xs font-semibold text-muted-foreground'>
            Khi nào
          </span>
          <span>Cuối tuần này</span>
        </div>
        <div className='hidden h-10 w-px bg-border md:block' />
        <div className='hidden flex-col px-4 md:flex'>
          <span className='text-xs font-semibold text-muted-foreground'>
            Nhóm
          </span>
          <span>4 người</span>
        </div>
        <Button size='xl' type='submit' variant='kinetic'>
          Bắt đầu lên kế hoạch <ArrowRightIcon />
        </Button>
      </form>
      <p className='mt-5 text-sm text-white/85'>
        Gợi ý:{' '}
        {SUGGESTIONS.map((s, i) => (
          <span key={s}>
            {i > 0 && ' · '}
            <button
              type='button'
              onClick={() => start(s)}
              className='underline underline-offset-2 hover:text-white'
            >
              {s}
            </button>
          </span>
        ))}
      </p>
    </div>
  );
}
