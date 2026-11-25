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
    <div className='container-app grid gap-6 py-6 md:grid-cols-[250px_1fr] md:gap-8 md:py-8'>
      <aside className='md:sticky md:top-[84px] md:self-start'>
        <div className='mb-3 flex items-center gap-3 px-1'>
          <UserAvatar size='lg' user={user} />
          <div className='min-w-0'>
            <p className='truncate font-bold'>{user.fullName}</p>
            <p className='truncate text-xs text-muted-foreground'>
              {user.email}
            </p>
          </div>
        </div>
        <nav
          aria-label='Hồ sơ'
          className='-mx-4 flex gap-1 overflow-x-auto px-4 md:mx-0 md:flex-col md:overflow-visible md:px-0'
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
      </aside>
      <div className='min-w-0'>{children}</div>
    </div>
  );
}
