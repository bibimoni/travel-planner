'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import {
  LandmarkIcon,
  UserRoundIcon,
  ShieldCheckIcon,
  SlidersHorizontalIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { PageHero } from '@/shared/components/PageHero';
import { LegalLink } from '@/shared/components/LegalLink';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { useCurrentUser } from '@/modules/auth/services/auth.query';

const TABS = [
  {
    label: 'Sở thích du lịch',
    icon: SlidersHorizontalIcon,
    href: ROUTES.PROFILE.PREFERENCES,
  },
  {
    icon: UserRoundIcon,
    href: ROUTES.PROFILE.INFO,
    label: 'Thông tin cá nhân',
  },
  {
    icon: ShieldCheckIcon,
    href: ROUTES.PROFILE.SECURITY,
    label: 'Đăng nhập và bảo mật',
  },
  {
    icon: LandmarkIcon,
    href: ROUTES.PROFILE.BANK,
    label: 'Tài khoản nhận tiền',
  },
];

/** Left menu + content of the profile pages (frames prof-*). */
export function ProfileShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const user = useCurrentUser();

  return (
    <>
      <PageHero
        eyebrow='Tài khoản'
        title={user.fullName}
        description={`@${user.username} · ${user.email}`}
        aside={
          <UserAvatar
            size='xl'
            user={user}
            className='shrink-0 ring-4 ring-white/25'
          />
        }
      />
      <div className='container-app grid grid-cols-[minmax(0,1fr)] gap-6 py-6 lg:grid-cols-[230px_minmax(0,1fr)] lg:gap-8 lg:py-8'>
        <aside className='lg:sticky lg:top-[84px] lg:self-start'>
          <nav
            aria-label='Hồ sơ'
            className='-mx-4 flex gap-1 overflow-x-auto px-4 lg:mx-0 lg:flex-col lg:overflow-visible lg:px-0'
          >
            {TABS.map(({ href, label, icon: Icon }) => {
              const active = pathname === href;
              return (
                <Link
                  key={href}
                  href={href}
                  aria-current={active ? 'page' : undefined}
                  className={cn(
                    'flex shrink-0 items-center gap-2.5 rounded-md px-3 py-2.5 text-sm font-medium whitespace-nowrap transition-colors',
                    active
                      ? 'bg-primary-tint-soft font-bold text-primary-hover'
                      : 'text-muted-foreground hover:bg-secondary hover:text-foreground'
                  )}
                >
                  <Icon className='size-[18px]' /> {label}
                </Link>
              );
            })}
          </nav>
          <p className='mt-4 hidden flex-col gap-1.5 border-t px-3 pt-4 text-[13px] lg:flex'>
            <LegalLink doc='terms' />
            <LegalLink doc='privacy' />
          </p>
        </aside>
        <div className='min-w-0'>
          {children}
          <p className='mt-6 flex flex-wrap gap-x-5 gap-y-1.5 text-[13px] lg:hidden'>
            <LegalLink doc='terms' />
            <LegalLink doc='privacy' />
          </p>
        </div>
      </div>
    </>
  );
}
