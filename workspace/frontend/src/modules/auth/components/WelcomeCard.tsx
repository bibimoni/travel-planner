'use client';

import Link from 'next/link';
import Image from 'next/image';

import { givenName } from '@/shared/lib/format';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { useMe } from '@/modules/auth/services/auth.query';
import { PageLoader } from '@/shared/components/PageLoader';

const NODES = [
  {
    x: '8%',
    y: '0%',
    label: 'MA',
    note: 'dưới 800k',
    tint: 'bg-[#FDE68A] text-warning-text',
  },
  {
    y: '6%',
    x: '72%',
    label: 'LH',
    note: 'cà phê trứng',
    tint: 'bg-kinetic-tint text-kinetic-text',
  },
  {
    x: '8%',
    y: '68%',
    label: 'QT',
    note: 'đi bộ ít',
    tint: 'bg-secondary text-muted-foreground',
  },
  {
    x: '72%',
    y: '64%',
    label: 'Bạn',
    note: 'sở thích của bạn',
    tint: 'bg-primary text-white',
  },
];

/** Frame auth-welcome: shown once after the account is created. */
export function WelcomeCard() {
  const { data: user } = useMe();
  if (!user) return <PageLoader />;

  return (
    <div>
      <div
        aria-hidden
        className='relative mx-auto mb-8 aspect-[3/2] w-full max-w-[432px]'
      >
        <svg
          fill='none'
          viewBox='0 0 288 192'
          className='absolute inset-0 size-full overflow-visible'
        >
          <path
            stroke='#7CCFF5'
            strokeWidth='1.5'
            d='M50 28 L144 92'
            strokeDasharray='5 5'
          />
          <path
            stroke='#FDBA9A'
            strokeWidth='1.5'
            d='M232 34 L144 92'
            strokeDasharray='5 5'
          />
          <path
            stroke='#FDBA9A'
            strokeWidth='1.5'
            d='M50 156 L144 92'
            strokeDasharray='5 5'
          />
          <path
            stroke='#7CCFF5'
            strokeWidth='1.5'
            d='M232 150 L144 92'
            strokeDasharray='5 5'
          />
        </svg>
        <span className='absolute top-1/2 left-1/2 grid size-24 -translate-x-1/2 -translate-y-1/2 place-items-center rounded-3xl sm:size-28 bg-card shadow-card-hover'>
          <Image
            width={64}
            height={64}
            alt='HarmoTrek'
            src='/images/logo.png'
            className='sm:size-[76px]'
          />
        </span>
        {NODES.map(n => (
          <span
            key={n.label}
            style={{ top: n.y, left: n.x }}
            className='absolute flex w-28 -translate-x-1/4 flex-col items-center gap-1.5 sm:w-36'
          >
            <span
              className={`grid size-12 place-items-center rounded-full text-sm font-bold sm:size-16 sm:text-base ${n.tint}`}
            >
              {n.label}
            </span>
            <span className='text-xs text-muted-foreground sm:text-sm'>
              {n.note}
            </span>
          </span>
        ))}
      </div>
      <h1 className='mb-3 text-[34px] font-bold tracking-[-0.03em]'>
        Xin chào {givenName(user.fullName)}!
      </h1>
      <p className='mb-6 text-muted-foreground'>
        Tài khoản đã được tạo. Dành 1 phút cho HarmoTrek biết sở thích của bạn,
        các chuyến đi sau sẽ tự điền sẵn thông tin này.
      </p>
      <Button asChild size='xl' className='mb-4 w-full'>
        <Link href={ROUTES.ONBOARDING.STEP(1)}>Thiết lập sở thích</Link>
      </Button>
      <div className='text-center'>
        <Link
          href={ROUTES.DASHBOARD}
          className='text-sm font-semibold underline'
        >
          Bỏ qua, để sau
        </Link>
      </div>
    </div>
  );
}
