import Image from 'next/image';

import { Logo } from '@/shared/components/Logo';

/**
 * Two-column frame of every auth screen (frames auth-*): photo of Cầu Thê Húc
 * on the left, form on the right. On mobile the photo becomes a short banner.
 */
export function AuthShell({ children }: { children: React.ReactNode }) {
  return (
    <div className='flex min-h-dvh flex-col bg-background lg:flex-row'>
      <aside className='relative flex h-56 shrink-0 flex-col justify-between overflow-hidden bg-ink p-6 text-white sm:h-72 lg:sticky lg:top-0 lg:h-dvh lg:w-1/2 lg:px-10 lg:py-9'>
        {/* Own positioned box: next/image `fill` needs a relative/absolute parent, and the aside is sticky on desktop. */}
        <div className='absolute inset-0'>
          <Image
            fill
            priority
            src='/images/places/cau-the-huc.jpg'
            sizes='(min-width: 1024px) 50vw, 100vw'
            className='object-cover object-[40%_50%]'
            alt='Cầu Thê Húc sơn đỏ bắc qua mặt hồ, bóng cầu in xuống nước'
          />
        </div>
        {/* Navy scrim (DESIGN.md: photo scrims are navy, never brand-tinted). */}
        <div className='absolute inset-0 bg-[linear-gradient(rgba(8,18,38,0.5)_0%,rgba(8,18,38,0)_30%,rgba(8,18,38,0)_45%,rgba(8,18,38,0.82)_100%)]' />
        {/* Glass chip: the blue mark stays readable on any photo. */}
        <Logo className='relative self-start rounded-full bg-white/85 py-1.5 pr-4 pl-2.5 shadow-card backdrop-blur-md' />
        <div className='relative max-w-[480px] space-y-3.5'>
          <h2 className='text-3xl leading-[1.08] font-bold tracking-[-0.03em] lg:text-[44px]'>
            Lịch trình nhóm,
            <br />
            hợp ý mọi người.
          </h2>
          <p className='hidden text-white/85 sm:block'>
            Đăng nhập để tiếp tục lên kế hoạch cùng nhóm: hội thoại, phương án
            lịch trình và sổ chi tiêu.
          </p>
        </div>
      </aside>
      <main className='flex flex-1 items-start justify-center px-6 py-10 lg:items-center lg:py-12'>
        <div className='w-full max-w-[440px]'>{children}</div>
      </main>
    </div>
  );
}

export function AuthHeading({
  title,
  children,
}: {
  title: string;
  children?: React.ReactNode;
}) {
  return (
    <div className='mb-6 space-y-2'>
      <h1 className='text-[28px] leading-tight font-bold tracking-[-0.03em] lg:text-[34px]'>
        {title}
      </h1>
      {children && (
        <div className='text-[15px] text-muted-foreground'>{children}</div>
      )}
    </div>
  );
}
