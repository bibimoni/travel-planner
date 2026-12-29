'use client';

import type { FriendsTab } from '@/modules/friends/components/FriendsPopover';
import type {
  AppNotification,
  NotificationKind,
} from '@/modules/notifications/types';

import { useState } from 'react';

import { useRouter, usePathname } from 'next/navigation';
import {
  BellIcon,
  FlagIcon,
  MailIcon,
  InboxIcon,
  WalletIcon,
  CompassIcon,
  UserPlusIcon,
  BarChart3Icon,
  UserCheckIcon,
  CheckCheckIcon,
  UsersRoundIcon,
  ChevronRightIcon,
  AlertTriangleIcon,
  ClipboardListIcon,
  CalendarCheck2Icon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { formatRelative } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { RichText } from '@/shared/components/RichText';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { InvitationsDialog } from '@/modules/invitations/components/InvitationsDialog';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/shared/components/ui/popover';
import {
  Sheet,
  SheetTitle,
  SheetContent,
  SheetTrigger,
} from '@/shared/components/ui/sheet';
import {
  useNotifications,
  useOpenNotification,
  useNotificationStream,
} from '@/modules/notifications/services/notifications.query';

type Filter = 'all' | 'unread';

const TRIGGER_CLASS =
  'relative grid size-10 place-items-center rounded-md text-foreground transition-colors outline-none hover:bg-secondary focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:bg-secondary';

const FRIEND_REQUESTS_LINK = '/friends/requests';
const FRIENDS_LINK = '/friends';

type KindVisual = {
  tone: string;
  Icon: typeof BellIcon;
};

const kindVisual = (kind: NotificationKind): KindVisual => {
  switch (kind) {
    case 'friend_request.received':
      return {
        Icon: UserPlusIcon,
        tone: 'bg-primary-tint text-primary-hover',
      };
    case 'friend_request.accepted':
      return {
        Icon: UserCheckIcon,
        tone: 'bg-primary-tint text-primary-hover',
      };
    case 'invitation':
    case 'trip_invite.received':
      return {
        Icon: MailIcon,
        tone: 'bg-kinetic-tint text-kinetic-text',
      };
    case 'plan_kept':
    case 'plan.finalized':
    case 'plan.recalculated':
      return {
        Icon: CalendarCheck2Icon,
        tone: 'bg-primary-tint text-primary-hover',
      };
    case 'plan.deleted':
    case 'trip.warning':
    case 'plan.resuggest_failed':
    case 'requirement.budget_too_low':
      return {
        Icon: AlertTriangleIcon,
        tone: 'bg-warning-tint text-warning-text',
      };
    case 'declaration_reminder':
      return {
        Icon: ClipboardListIcon,
        tone: 'bg-warning-tint text-warning-text',
      };
    case 'expense':
      return {
        Icon: WalletIcon,
        tone: 'bg-primary-tint text-primary-hover',
      };
    case 'poll':
      return {
        Icon: BarChart3Icon,
        tone: 'bg-primary-tint text-primary-hover',
      };
    case 'group.role_changed':
    case 'group.member_removed':
      return {
        Icon: UsersRoundIcon,
        tone: 'bg-secondary text-foreground',
      };
    case 'trip.ended':
      return {
        Icon: FlagIcon,
        tone: 'bg-secondary text-muted-foreground',
      };
    case 'trip_updated':
      return {
        Icon: CompassIcon,
        tone: 'bg-secondary text-foreground',
      };
    default:
      return {
        Icon: BellIcon,
        tone: 'bg-secondary text-muted-foreground',
      };
  }
};

const isToday = (iso: string) => {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return false;
  const now = new Date();
  return (
    date.getFullYear() === now.getFullYear() &&
    date.getMonth() === now.getMonth() &&
    date.getDate() === now.getDate()
  );
};

/**
 * Self-contained notification center in the header (UC-05-0014):
 * Popover on desktop, bottom Sheet on mobile, with in-place routing for
 * invitations and friends — no separate /notifications page needed.
 */
export function NotificationBell({
  onOpenFriends,
}: {
  onOpenFriends?: (tab: FriendsTab) => void;
}) {
  const [open, setOpen] = useState(false);
  const [filter, setFilter] = useState<Filter>('all');
  const wide = useMediaQuery('(min-width: 640px)');
  const list = useNotifications();
  useNotificationStream();
  // Open only on the page it was opened from: accepting moves to the trip.
  const pathname = usePathname();
  const [invitesAt, setInvitesAt] = useState<null | string>(null);

  const items = list.data ?? [];
  const unread = items.filter(n => !n.read).length;
  const label = unread ? `Thông báo, ${unread} chưa đọc` : 'Thông báo';

  const triggerContent = (
    <>
      <BellIcon className='size-5' />
      {unread > 0 && (
        <span className='tnum absolute top-1 right-1 grid h-4 min-w-4 place-items-center rounded-full bg-kinetic px-1 text-[10px] font-bold text-white ring-2 ring-card'>
          {unread > 99 ? '99+' : unread}
        </span>
      )}
    </>
  );

  const panel = (
    <NotificationPanel
      filter={filter}
      unread={unread}
      onFilter={setFilter}
      onOpenFriends={onOpenFriends}
      onClose={() => setOpen(false)}
      onInvitations={() => setInvitesAt(pathname)}
      listClassName={
        wide
          ? 'max-h-[min(520px,68dvh)] overflow-y-auto'
          : 'flex-1 overflow-y-auto'
      }
    />
  );

  return (
    <>
      <InvitationsDialog
        open={invitesAt === pathname}
        onClose={() => setInvitesAt(null)}
      />
      {wide ? (
        <Popover open={open} onOpenChange={setOpen}>
          <PopoverTrigger aria-label={label} className={TRIGGER_CLASS}>
            {triggerContent}
          </PopoverTrigger>
          <PopoverContent
            align='end'
            sideOffset={8}
            className='w-[min(420px,calc(100vw-2rem))] overflow-hidden rounded-xl border bg-card p-0 shadow-panel'
          >
            {panel}
          </PopoverContent>
        </Popover>
      ) : (
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger aria-label={label} className={TRIGGER_CLASS}>
            {triggerContent}
          </SheetTrigger>
          <SheetContent
            side='bottom'
            showCloseButton={false}
            className='max-h-[82dvh] gap-0 overflow-hidden rounded-t-2xl bg-card p-0'
          >
            <SheetTitle className='sr-only'>Thông báo</SheetTitle>
            <div
              aria-hidden
              className='mx-auto mt-2.5 mb-1 h-1 w-10 shrink-0 rounded-full bg-border'
            />
            {panel}
          </SheetContent>
        </Sheet>
      )}
    </>
  );
}

function NotificationPanel({
  filter,
  unread,
  onClose,
  onFilter,
  listClassName,
  onInvitations,
  onOpenFriends,
}: {
  unread: number;
  filter: Filter;
  onClose: () => void;
  listClassName: string;
  onInvitations: () => void;
  onFilter: (next: Filter) => void;
  onOpenFriends?: (tab: FriendsTab) => void;
}) {
  return (
    <div className='flex min-h-0 flex-1 flex-col'>
      <div className='flex items-center justify-between gap-3 border-b bg-card px-4 py-3'>
        <div className='flex items-center gap-2'>
          <p className='text-[15px] font-bold tracking-[-0.01em] text-foreground'>
            Thông báo
          </p>
          {unread > 0 && (
            <span className='tnum rounded-full bg-primary-tint px-2 py-0.5 text-[11px] font-bold text-primary-hover'>
              {unread} mới
            </span>
          )}
        </div>

        <div
          role='tablist'
          aria-label='Lọc thông báo'
          className='inline-flex rounded-lg bg-secondary p-0.5'
        >
          {(
            [
              ['all', 'Tất cả'],
              ['unread', 'Chưa đọc'],
            ] as const
          ).map(([value, text]) => {
            const active = filter === value;
            return (
              <button
                role='tab'
                key={value}
                type='button'
                aria-selected={active}
                onClick={() => onFilter(value)}
                className={cn(
                  'rounded-md px-2.5 py-1 text-xs font-semibold transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
                  active
                    ? 'bg-card text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'
                )}
              >
                {text}
              </button>
            );
          })}
        </div>
      </div>

      <NotificationList
        filter={filter}
        onOpened={onClose}
        className={listClassName}
        onInvitations={onInvitations}
        onOpenFriends={onOpenFriends}
        onShowAll={() => onFilter('all')}
      />
    </div>
  );
}

function NotificationList({
  filter,
  onOpened,
  className,
  onShowAll,
  onInvitations,
  onOpenFriends,
}: {
  filter: Filter;
  className?: string;
  onOpened?: () => void;
  onShowAll?: () => void;
  onInvitations: () => void;
  onOpenFriends?: (tab: FriendsTab) => void;
}) {
  const router = useRouter();
  const list = useNotifications();
  const openOne = useOpenNotification();
  const items = list.data ?? [];
  const shown = filter === 'unread' ? items.filter(n => !n.read) : items;

  const onOpen = (id: string, link: string) =>
    openOne.mutate(id, {
      onSuccess: result => {
        onOpened?.();
        // Target deleted or no longer visible: show the notification only.
        if (!result.available) return;
        if (link === ROUTES.INVITATIONS) {
          onInvitations();
        } else if (link === FRIEND_REQUESTS_LINK && onOpenFriends) {
          onOpenFriends('received');
        } else if (link === FRIENDS_LINK && onOpenFriends) {
          onOpenFriends('friends');
        } else if (link) {
          router.push(link);
        }
      },
    });

  if (list.isPending) {
    return (
      <div className={cn('divide-y', className)}>
        {[0, 1, 2, 3].map(i => (
          <div key={i} className='flex items-start gap-3 px-4 py-3.5'>
            <Skeleton className='size-9 shrink-0 rounded-lg' />
            <div className='min-w-0 flex-1 space-y-2 pt-0.5'>
              <Skeleton className='h-3.5 w-11/12' />
              <Skeleton className='h-3 w-1/3' />
            </div>
          </div>
        ))}
      </div>
    );
  }

  if (list.isError) {
    return (
      <div
        className={cn(
          'flex flex-col items-center gap-3 px-6 py-10 text-center',
          className
        )}
      >
        <p className='text-sm text-muted-foreground'>
          Chưa tải được thông báo.
        </p>
        <Button size='sm' variant='outline' onClick={() => list.refetch()}>
          Tải lại
        </Button>
      </div>
    );
  }

  if (shown.length === 0) {
    return (
      <div
        className={cn(
          'flex flex-col items-center gap-2 px-6 py-12 text-center',
          className
        )}
      >
        <span className='grid size-11 place-items-center rounded-xl bg-secondary text-muted-foreground'>
          {filter === 'unread' ? (
            <CheckCheckIcon className='size-5' />
          ) : (
            <InboxIcon className='size-5' />
          )}
        </span>
        <p className='mt-1 text-sm font-semibold text-foreground'>
          {filter === 'unread'
            ? 'Bạn đã đọc hết thông báo'
            : 'Chưa có thông báo nào'}
        </p>
        <p className='max-w-[260px] text-xs leading-relaxed text-muted-foreground'>
          {filter === 'unread'
            ? 'Mọi cập nhật mới từ chuyến đi và bạn bè sẽ hiện tại đây.'
            : 'Lời mời tham gia chuyến đi, lịch trình đã chốt và lời mời kết bạn sẽ hiện tại đây.'}
        </p>
        {filter === 'unread' && items.length > 0 && onShowAll && (
          <Button
            size='sm'
            className='mt-2'
            variant='outline'
            onClick={onShowAll}
          >
            Xem tất cả ({items.length})
          </Button>
        )}
      </div>
    );
  }

  const today = shown.filter(n => isToday(n.createdAt));
  const earlier = shown.filter(n => !isToday(n.createdAt));
  const grouped = today.length > 0 && earlier.length > 0;

  const sections: { label?: string; rows: AppNotification[] }[] = grouped
    ? [
        { rows: today, label: 'Hôm nay' },
        { rows: earlier, label: 'Trước đó' },
      ]
    : [{ rows: shown }];

  return (
    <div className={className}>
      {sections.map((section, idx) => (
        <div key={section.label ?? idx}>
          {section.label && (
            <p className='sticky top-0 z-10 border-y bg-background/95 px-4 py-1.5 text-[11px] font-semibold text-subtle-foreground first:border-t-0'>
              {section.label}
            </p>
          )}
          <ul className='divide-y'>
            {section.rows.map(n => {
              const { Icon, tone } = kindVisual(n.kind);
              const opening = openOne.isPending && openOne.variables === n.id;
              return (
                <li key={n.id}>
                  <button
                    type='button'
                    disabled={opening}
                    onClick={() => onOpen(n.id, n.link)}
                    className={cn(
                      'group flex w-full items-start gap-3 px-4 py-3.5 text-left transition-colors outline-none focus-visible:bg-secondary disabled:opacity-60',
                      n.read
                        ? 'bg-card hover:bg-secondary/75'
                        : 'bg-primary-tint-soft/80 hover:bg-primary-tint-soft'
                    )}
                  >
                    {n.actor ? (
                      <UserAvatar size='sm' user={n.actor} />
                    ) : (
                      <span
                        className={cn(
                          'grid size-9 shrink-0 place-items-center rounded-lg',
                          tone
                        )}
                      >
                        <Icon className='size-4' />
                      </span>
                    )}
                    <span className='min-w-0 flex-1'>
                      <RichText
                        text={n.text}
                        className={cn(
                          'line-clamp-3 text-[13.5px] leading-[1.45]',
                          n.read
                            ? 'text-muted-foreground'
                            : 'font-medium text-foreground'
                        )}
                      />
                      <span className='mt-1 flex items-center gap-2 text-xs text-subtle-foreground'>
                        <span className='tnum'>
                          {formatRelative(n.createdAt)}
                        </span>
                        {/* Not colour-only (NFR-20): explicit text label alongside the dot. */}
                        {!n.read && (
                          <span className='inline-flex items-center gap-1 font-bold text-primary'>
                            <span
                              aria-hidden
                              className='size-1.5 rounded-full bg-primary'
                            />
                            Mới
                          </span>
                        )}
                      </span>
                    </span>
                    {n.link && (
                      <ChevronRightIcon
                        aria-hidden
                        className='mt-1 size-4 shrink-0 text-subtle-foreground/50 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground'
                      />
                    )}
                  </button>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </div>
  );
}
