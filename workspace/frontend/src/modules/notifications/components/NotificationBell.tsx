'use client';

import { useState } from 'react';

import Link from 'next/link';
import { BellIcon, InboxIcon } from 'lucide-react';
import { useRouter, usePathname } from 'next/navigation';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { formatRelative } from '@/shared/lib/format';
import { RichText } from '@/shared/components/RichText';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { InvitationsDialog } from '@/modules/invitations/components/InvitationsDialog';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/shared/components/ui/popover';
import {
  useNotifications,
  useOpenNotification,
  useNotificationStream,
} from '@/modules/notifications/services/notifications.query';

/**
 * Bell in the header (UC-05-0014). Lists the user's notifications newest
 * first with an unread filter. There is no "mark all read": opening a
 * notification is what marks it read, and the server does that.
 */
export function NotificationBell() {
  const [open, setOpen] = useState(false);
  const [filter, setFilter] = useState<'all' | 'unread'>('all');
  const list = useNotifications();
  useNotificationStream();
  // Open only on the page it was opened from: accepting moves to the trip.
  const pathname = usePathname();
  const [invitesAt, setInvitesAt] = useState<null | string>(null);

  const items = list.data ?? [];
  const unread = items.filter(n => !n.read).length;

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <InvitationsDialog
        open={invitesAt === pathname}
        onClose={() => setInvitesAt(null)}
      />
      <PopoverTrigger
        aria-label={unread ? `Thông báo, ${unread} chưa đọc` : 'Thông báo'}
        className='relative grid size-10 place-items-center rounded-md text-foreground transition-colors outline-none hover:bg-secondary focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:bg-secondary'
      >
        <BellIcon className='size-5' />
        {unread > 0 && (
          <span className='tnum absolute top-1 right-1 grid h-4 min-w-4 place-items-center rounded-full bg-kinetic px-1 text-[10px] font-bold text-white ring-2 ring-card'>
            {unread}
          </span>
        )}
      </PopoverTrigger>
      <PopoverContent
        align='end'
        className='w-[min(380px,calc(100vw-2rem))] p-0 shadow-card-hover'
      >
        <div className='flex items-center justify-between gap-3 border-b px-4 py-3'>
          <p className='font-bold'>Thông báo</p>
          <ToggleGroup
            size='sm'
            type='single'
            value={filter}
            className='rounded-md bg-secondary p-0.5'
            onValueChange={v => v && setFilter(v as 'all' | 'unread')}
          >
            <ToggleGroupItem value='all' className='h-7 px-2.5 text-xs'>
              Tất cả
            </ToggleGroupItem>
            <ToggleGroupItem value='unread' className='h-7 px-2.5 text-xs'>
              Chưa đọc{unread ? ` (${unread})` : ''}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>

        <NotificationList
          filter={filter}
          onOpened={() => setOpen(false)}
          className='max-h-[420px] overflow-y-auto'
          onInvitations={() => setInvitesAt(pathname)}
        />
        <Link
          href={ROUTES.NOTIFICATIONS}
          onClick={() => setOpen(false)}
          className='block border-t px-4 py-2.5 text-center text-sm font-semibold text-primary hover:bg-secondary'
        >
          Xem tất cả thông báo
        </Link>
      </PopoverContent>
    </Popover>
  );
}

/** The notification list, shared by the bell and the /notifications page. */
export function NotificationList({
  filter,
  onOpened,
  className,
  onInvitations,
}: {
  className?: string;
  onOpened?: () => void;
  filter: 'all' | 'unread';
  onInvitations: () => void;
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
        if (link === ROUTES.INVITATIONS) onInvitations();
        else router.push(link);
      },
    });

  return (
    <div className={className}>
      {list.isPending ? (
        <div className='space-y-3 p-4'>
          {[0, 1, 2].map(i => (
            <Skeleton key={i} className='h-12 w-full' />
          ))}
        </div>
      ) : list.isError ? (
        <p className='p-6 text-center text-sm text-muted-foreground'>
          Chưa tải được thông báo.{' '}
          <button
            onClick={() => list.refetch()}
            className='font-semibold text-primary underline'
          >
            Tải lại
          </button>
        </p>
      ) : shown.length === 0 ? (
        <div className='flex flex-col items-center gap-2 p-8 text-center text-sm text-muted-foreground'>
          <InboxIcon className='size-7' />
          {filter === 'unread'
            ? 'Bạn đã đọc hết thông báo.'
            : 'Chưa có thông báo nào.'}
        </div>
      ) : (
        <ul className='divide-y'>
          {shown.map(n => (
            <li key={n.id}>
              <button
                onClick={() => onOpen(n.id, n.link)}
                className={cn(
                  'flex w-full gap-3 px-4 py-3 text-left transition-colors outline-none hover:bg-secondary focus-visible:bg-secondary',
                  !n.read && 'bg-primary-tint-soft'
                )}
              >
                {n.actor ? (
                  <UserAvatar size='sm' user={n.actor} />
                ) : (
                  <span className='grid size-8 shrink-0 place-items-center rounded-full bg-secondary'>
                    <BellIcon className='size-4' />
                  </span>
                )}
                <span className='min-w-0 flex-1'>
                  <RichText
                    text={n.text}
                    className={cn(
                      'block text-sm',
                      n.read ? 'text-muted-foreground' : 'text-foreground'
                    )}
                  />
                  <span className='mt-0.5 flex items-center gap-2 text-xs text-subtle-foreground'>
                    {formatRelative(n.createdAt)}
                    {/* Not colour-only (NFR-17): an explicit label as well. */}
                    {!n.read && (
                      <span className='inline-flex items-center gap-1 font-bold text-primary'>
                        <span className='size-1.5 rounded-full bg-primary' />{' '}
                        Mới
                      </span>
                    )}
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
