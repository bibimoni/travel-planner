import Image from 'next/image';

import { cn } from '@/shared/lib/utils';

/**
 * Bold band at the top of a main page (DESIGN.md update 2026-11-26): brand
 * gradient, white title, optional eyebrow/description, actions on the right,
 * and an optional slot that overlaps the band's bottom edge (search, tabs).
 */
export function PageHero({
  title,
  aside,
  image,
  eyebrow,
  actions,
  children,
  className,
  description,
}: {
  /** Decorative photo on the right of the band, fading into the blue. */
  image?: string;
  className?: string;
  title: React.ReactNode;
  /** Extra content on the right of the title (avatar, stats). */
  aside?: React.ReactNode;
  eyebrow?: React.ReactNode;
  actions?: React.ReactNode;
  /** Content overlapping the bottom edge of the band. */
  children?: React.ReactNode;
  description?: React.ReactNode;
}) {
  return (
    <>
      <section
        className={cn(
          'relative isolate overflow-hidden bg-[#0B2A44] text-white',
          className
        )}
      >
        <div className='absolute inset-0 -z-10 bg-[radial-gradient(110%_140%_at_0%_0%,#1FABEC_0%,#0B72B9_40%,#0B2A44_100%)]' />
        {image && (
          <div className='absolute inset-y-0 right-0 -z-10 w-full mask-[linear-gradient(90deg,transparent_5%,black_75%)] md:w-3/5'>
            <Image
              fill
              alt=''
              priority
              src={image}
              className='object-cover'
              sizes='(min-width: 768px) 60vw, 100vw'
            />
            <div className='absolute inset-0 bg-[#0B2A44]/35' />
          </div>
        )}
        {/* Soft decorative rings, like route circles on a map. */}
        <div
          aria-hidden
          className='absolute -top-24 -right-16 -z-10 size-80 rounded-full border-[28px] border-white/6'
        />
        <div
          aria-hidden
          className='absolute -right-4 -bottom-28 -z-10 size-64 rounded-full border-[18px] border-white/5'
        />
        <div
          className={cn(
            'mx-auto flex w-full max-w-[1320px] animate-rise-in flex-wrap items-end justify-between gap-6 px-4 pt-10 md:px-8',
            children ? 'pb-16' : 'pb-10'
          )}
        >
          <div className='flex min-w-0 items-center gap-5'>
            {aside}
            <div className='min-w-0'>
              {eyebrow && (
                <p className='mb-2 text-xs font-bold tracking-[0.08em] text-white/75 uppercase'>
                  {eyebrow}
                </p>
              )}
              <h1 className='text-[34px] leading-tight font-bold tracking-[-0.03em] md:text-[44px]'>
                {title}
              </h1>
              {description && (
                <p className='mt-2 max-w-2xl text-white/80'>{description}</p>
              )}
            </div>
          </div>
          {actions && (
            <div className='flex flex-wrap items-center gap-2'>{actions}</div>
          )}
        </div>
      </section>
      {children && (
        <div className='relative mx-auto -mt-8 w-full max-w-[1320px] px-4 md:px-8'>
          {children}
        </div>
      )}
    </>
  );
}

/** White button for use on the hero band. */
export const heroButton = 'bg-white text-ink hover:bg-white/90';
