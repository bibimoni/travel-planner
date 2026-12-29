'use client';

import Link from 'next/link';
import { cva } from 'class-variance-authority';

import { cn } from '@/shared/lib/utils';
import { Logo } from '@/shared/components/Logo';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { useMe } from '@/modules/auth/services/auth.query';
import {
  useHeaderVariant,
  type HeaderVariant,
} from '@/shared/hooks/useHeaderVariant';

/** Must match the hero's negative top margin in LandingPage. */
export const SITE_HEADER_HEIGHT = 'h-[76px]';

const headerVariants = cva(
  'sticky top-0 z-50 w-full transition-[background-color,border-color] duration-300',
  {
    defaultVariants: { variant: 'default' },
    variants: {
      variant: {
        default: 'border-b border-border bg-card',
        // `header-glass` is the hook for `[.header-glass_&]:` styles in children.
        glass: cn(
          'header-glass',
          'border-b border-transparent bg-white/1 backdrop-blur-[3.5px]'
        ),
      },
    },
  }
);

const navLinkVariants = cva(
  'hidden rounded-md px-3 py-2 text-[15px] font-semibold transition-colors lg:block',
  {
    defaultVariants: { active: false, variant: 'default' },
    variants: {
      active: { true: '', false: '' },
      variant: {
        glass: 'hover:bg-white/10',
        default: 'hover:bg-secondary',
      },
    },
    compoundVariants: [
      {
        active: false,
        variant: 'glass',
        className: 'text-white/85 hover:text-white',
      },
      {
        active: true,
        variant: 'glass',
        className: 'text-white underline underline-offset-8',
      },
      {
        active: false,
        variant: 'default',
        className: 'text-muted-foreground hover:text-foreground',
      },
      {
        active: true,
        variant: 'default',
        className: 'bg-primary-tint-soft text-primary-hover',
      },
    ],
  }
);

const NAV = [
  { href: '#kham-pha', label: 'Khám phá' },
  { href: '#tham-khao', label: 'Chuyến đi tham khảo' },
  { href: '#cach-hoat-dong', label: 'Cách hoạt động' },
];

/**
 * Public header (frame `landing`). Sticky; glass over the hero, white after.
 */
export function SiteHeader({
  initialVariant = 'default',
}: {
  /** Variant before the hero is observed; it then follows the scroll. */
  initialVariant?: HeaderVariant;
}) {
  const variant = useHeaderVariant(initialVariant);
  const { data: user } = useMe();

  return (
    <header className={headerVariants({ variant })}>
      <div
        className={cn(
          'container-app flex items-center gap-4',
          SITE_HEADER_HEIGHT
        )}
      >
        <Logo />
        <nav aria-label='Chính' className='ml-auto flex items-center gap-1'>
          {NAV.map(item => (
            <a
              key={item.href}
              href={item.href}
              className={navLinkVariants({ variant })}
            >
              {item.label}
            </a>
          ))}
          {user ? (
            <Button
              asChild
              className='[.header-glass_&]:bg-white [.header-glass_&]:text-ink [.header-glass_&]:hover:bg-white/90'
            >
              <Link href={ROUTES.DASHBOARD}>Trang của tôi</Link>
            </Button>
          ) : (
            <>
              <Link
                href={ROUTES.AUTH.LOGIN}
                className={cn(navLinkVariants({ variant }), 'block')}
              >
                Đăng nhập
              </Link>
              <Button
                asChild
                className='[.header-glass_&]:bg-white [.header-glass_&]:text-ink [.header-glass_&]:hover:bg-white/90'
              >
                <Link href={ROUTES.AUTH.SIGNUP}>Đăng ký</Link>
              </Button>
            </>
          )}
        </nav>
      </div>
    </header>
  );
}
