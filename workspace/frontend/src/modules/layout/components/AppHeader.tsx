'use client';

import { useState } from 'react';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import {
  MenuIcon,
  LogOutIcon,
  LandmarkIcon,
  UserRoundIcon,
  CircleHelpIcon,
  ShieldCheckIcon,
  SlidersHorizontalIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Logo } from '@/shared/components/Logo';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { useLogout, useCurrentUser } from '@/modules/auth/services/auth.query';
import { NotificationBell } from '@/modules/notifications/components/NotificationBell';
import {
  FriendsPopover,
  type FriendsTab,
} from '@/modules/friends/components/FriendsPopover';
import {
  Sheet,
  SheetTitle,
  SheetContent,
  SheetTrigger,
} from '@/shared/components/ui/sheet';
import {
  DropdownMenu,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuContent,
  DropdownMenuTrigger,
  DropdownMenuSeparator,
} from '@/shared/components/ui/dropdown-menu';

const NAV = [
  { href: ROUTES.DASHBOARD, label: 'Trang của tôi', match: [ROUTES.DASHBOARD] },
  { match: ['/trips'], label: 'Chuyến đi', href: ROUTES.TRIPS.LIST },
  { label: 'Khám phá', match: ['/explore'], href: ROUTES.EXPLORE },
  { label: 'Cộng đồng', match: ['/community'], href: ROUTES.COMMUNITY },
];

const PROFILE_LINKS = [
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

const isActive = (pathname: string, match: string[]) =>
  match.some(m => pathname === m || pathname.startsWith(`${m}/`));

/** Header of every signed-in page. */
export function AppHeader() {
  const pathname = usePathname();
  const user = useCurrentUser();
  const logout = useLogout();
  const [confirmLogout, setConfirmLogout] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [friendsOpen, setFriendsOpen] = useState(false);
  const [friendsTab, setFriendsTab] = useState<FriendsTab>('friends');

  return (
    <header className='sticky top-0 z-40 border-b bg-card'>
      <div className='flex h-[60px] w-full items-center gap-2 px-4 md:gap-4 md:px-6'>
        <Sheet open={menuOpen} onOpenChange={setMenuOpen}>
          <SheetTrigger asChild>
            <Button
              size='icon'
              variant='ghost'
              aria-label='Mở menu'
              className='md:hidden'
            >
              <MenuIcon />
            </Button>
          </SheetTrigger>
          <SheetContent side='left' className='w-72 p-4'>
            <SheetTitle className='sr-only'>Menu</SheetTitle>
            <Logo className='mb-4' href={ROUTES.DASHBOARD} />
            <nav className='flex flex-col gap-1'>
              {NAV.map(item => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMenuOpen(false)}
                  aria-current={
                    isActive(pathname, item.match) ? 'page' : undefined
                  }
                  className={cn(
                    'rounded-md px-3 py-2.5 font-medium',
                    isActive(pathname, item.match)
                      ? 'bg-primary-tint-soft text-primary-hover'
                      : 'text-muted-foreground hover:bg-secondary'
                  )}
                >
                  {item.label}
                </Link>
              ))}
            </nav>
          </SheetContent>
        </Sheet>

        <Logo href={ROUTES.DASHBOARD} />

        <nav
          aria-label='Chính'
          className='ml-2 hidden items-center gap-1 md:flex'
        >
          {NAV.map(item => {
            const active = isActive(pathname, item.match);
            return (
              <Link
                key={item.href}
                href={item.href}
                aria-current={active ? 'page' : undefined}
                className={cn(
                  'rounded-md px-3 py-2 text-[15px] font-medium transition-colors',
                  active
                    ? 'bg-primary-tint-soft text-primary-hover'
                    : 'text-foreground/80 hover:bg-secondary hover:text-foreground'
                )}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>

        <div className='ml-auto flex items-center gap-1'>
          <Button
            asChild
            size='icon'
            variant='ghost'
            data-tour='tour-replay'
            aria-label='Xem lại hướng dẫn'
            className='hidden sm:inline-flex'
          >
            <Link href={`${ROUTES.DASHBOARD}?tour=1`}>
              <CircleHelpIcon className='size-5' />
            </Link>
          </Button>
          <FriendsPopover
            tab={friendsTab}
            open={friendsOpen}
            onTabChange={setFriendsTab}
            onOpenChange={setFriendsOpen}
          />
          <span data-tour='bell'>
            <NotificationBell
              onOpenFriends={nextTab => {
                setFriendsTab(nextTab);
                setFriendsOpen(true);
              }}
            />
          </span>
          <DropdownMenu>
            <DropdownMenuTrigger
              aria-label='Tài khoản của bạn'
              className='rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2'
            >
              <UserAvatar user={user} />
            </DropdownMenuTrigger>
            <DropdownMenuContent align='end' className='w-64'>
              <DropdownMenuLabel className='font-normal'>
                <p className='font-semibold'>{user.fullName}</p>
                <p className='truncate text-xs text-muted-foreground'>
                  @{user.username} · {user.email}
                </p>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              {PROFILE_LINKS.map(({ href, label, icon: Icon }) => (
                <DropdownMenuItem asChild key={href}>
                  <Link href={href}>
                    <Icon /> {label}
                  </Link>
                </DropdownMenuItem>
              ))}
              <DropdownMenuSeparator />
              <DropdownMenuItem onSelect={() => setConfirmLogout(true)}>
                <LogOutIcon /> Đăng xuất
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      <ConfirmDialog
        title='Đăng xuất?'
        open={confirmLogout}
        confirmLabel='Đăng xuất'
        pending={logout.isPending}
        onOpenChange={setConfirmLogout}
        onConfirm={() => logout.mutate()}
      >
        <p>
          Bạn sẽ về trang chủ. Hội thoại và dữ liệu của bạn vẫn được giữ cho lần
          đăng nhập sau.
        </p>
      </ConfirmDialog>
    </header>
  );
}
