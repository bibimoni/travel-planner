'use client';

import type { UserBrief } from '@/shared/types/domain';

import { useState } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { CheckIcon, UserPlusIcon, UsersRoundIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { formatRelative } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { AddFriendDialog } from '@/modules/friends/components/FriendsPage';
import {
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
} from '@/shared/components/ui/tabs';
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
  useFriends,
  useFriendRequests,
  useAcceptFriendRequest,
  useDeclineFriendRequest,
} from '@/modules/friends/services/friends.query';

type Tab = 'friends' | 'received';

const TRIGGER_CLASS =
  'relative grid size-10 place-items-center rounded-md text-foreground transition-colors outline-none hover:bg-secondary focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:bg-secondary';

/**
 * Friends in the header (UC-02-0004…0007): a small panel next to the bell for
 * the everyday actions, a popover on wide screens and a bottom sheet on phones.
 * Sent requests and unfriending stay on /friends.
 */
export function FriendsPopover() {
  const [open, setOpen] = useState(false);
  const [adding, setAdding] = useState(false);
  const [tab, setTab] = useState<Tab>('friends');
  const wide = useMediaQuery('(min-width: 640px)');
  const requests = useFriendRequests();

  const received = requests.data?.received ?? [];
  const label = received.length
    ? `Bạn bè, ${received.length} lời mời`
    : 'Bạn bè';
  const icon = (
    <>
      <UsersRoundIcon className='size-5' />
      {received.length > 0 && (
        <span className='tnum absolute top-1 right-1 grid h-4 min-w-4 place-items-center rounded-full bg-kinetic px-1 text-[10px] font-bold text-white ring-2 ring-card'>
          {received.length}
        </span>
      )}
    </>
  );
  const panel = (
    <FriendsPanel
      tab={tab}
      onTab={setTab}
      onClose={() => setOpen(false)}
      onAdd={() => {
        setOpen(false);
        setAdding(true);
      }}
    />
  );

  return (
    <>
      {wide ? (
        <Popover open={open} onOpenChange={setOpen}>
          <PopoverTrigger aria-label={label} className={TRIGGER_CLASS}>
            {icon}
          </PopoverTrigger>
          <PopoverContent
            align='end'
            className='w-[360px] p-0 shadow-card-hover'
          >
            {panel}
          </PopoverContent>
        </Popover>
      ) : (
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger aria-label={label} className={TRIGGER_CLASS}>
            {icon}
          </SheetTrigger>
          <SheetContent
            side='bottom'
            showCloseButton={false}
            className='max-h-[80dvh] gap-0 rounded-t-2xl p-0'
          >
            <SheetTitle className='sr-only'>Bạn bè</SheetTitle>
            <div
              aria-hidden
              className='mx-auto mt-2 h-1 w-10 rounded-full bg-border'
            />
            {panel}
          </SheetContent>
        </Sheet>
      )}

      <AddFriendDialog
        open={adding}
        onOpenChange={setAdding}
        onGoReceived={() => {
          setAdding(false);
          setTab('received');
          setOpen(true);
        }}
      />
    </>
  );
}

function FriendsPanel({
  tab,
  onAdd,
  onTab,
  onClose,
}: {
  tab: Tab;
  onAdd: () => void;
  onClose: () => void;
  onTab: (t: Tab) => void;
}) {
  const friends = useFriends();
  const requests = useFriendRequests();
  const received = requests.data?.received ?? [];

  return (
    <div className='flex min-h-0 flex-1 flex-col'>
      <div className='flex items-center justify-between gap-3 border-b px-4 py-3'>
        <p className='font-bold'>Bạn bè</p>
        <Button size='sm' onClick={onAdd} variant='outline'>
          <UserPlusIcon /> Thêm bạn
        </Button>
      </div>

      <Tabs value={tab} onValueChange={v => onTab(v as Tab)}>
        <TabsList className='m-3 mb-0'>
          <TabsTrigger value='friends'>
            Bạn bè{friends.data ? ` (${friends.data.length})` : ''}
          </TabsTrigger>
          <TabsTrigger value='received'>
            Lời mời{received.length ? ` (${received.length})` : ''}
          </TabsTrigger>
        </TabsList>
        <TabsContent value='friends' className='mt-0'>
          <FriendRows />
        </TabsContent>
        <TabsContent value='received' className='mt-0'>
          <ReceivedRows />
        </TabsContent>
      </Tabs>

      <Link
        onClick={onClose}
        href={ROUTES.FRIENDS}
        className='block border-t px-4 py-2.5 text-center text-sm font-semibold text-primary hover:bg-secondary'
      >
        Quản lý bạn bè
      </Link>
    </div>
  );
}

const Rows = ({ children }: { children: React.ReactNode }) => (
  <ul className='max-h-[360px] divide-y overflow-y-auto'>{children}</ul>
);

const Empty = ({ children }: { children: React.ReactNode }) => (
  <p className='px-4 py-8 text-center text-sm text-muted-foreground'>
    {children}
  </p>
);

const Loading = () => (
  <div className='space-y-2 p-3'>
    {[0, 1, 2].map(i => (
      <Skeleton key={i} className='h-10 w-full' />
    ))}
  </div>
);

function Person({
  sub,
  user,
  children,
}: {
  sub?: string;
  user: UserBrief;
  children?: React.ReactNode;
}) {
  return (
    <li className='flex items-center gap-3 px-4 py-2.5'>
      <UserAvatar size='sm' user={user} />
      <div className='min-w-0 flex-1'>
        <p className='truncate text-sm font-semibold'>{user.fullName}</p>
        {sub && <p className='truncate text-xs text-muted-foreground'>{sub}</p>}
      </div>
      {children}
    </li>
  );
}

function FriendRows() {
  const { data, isError, refetch, isPending } = useFriends();

  if (isPending) return <Loading />;
  if (isError) {
    return (
      <Empty>
        Chưa tải được danh sách.{' '}
        <button
          onClick={() => refetch()}
          className='font-semibold text-primary underline'
        >
          Tải lại
        </button>
      </Empty>
    );
  }
  if (!data.length) return <Empty>Bạn chưa có bạn bè nào.</Empty>;
  return (
    <Rows>
      {data.map(f => (
        <Person user={f.user} key={f.user.id} />
      ))}
    </Rows>
  );
}

function ReceivedRows() {
  const { data, isPending } = useFriendRequests();
  const accept = useAcceptFriendRequest();
  const decline = useDeclineFriendRequest();
  const onError = (e: unknown) => toast.error(ApiError.from(e).message);

  if (isPending) return <Loading />;
  const items = data?.received ?? [];
  if (!items.length) return <Empty>Chưa có lời mời nào gửi tới bạn.</Empty>;
  return (
    <Rows>
      {items.map(r => (
        <Person
          key={r.id}
          user={r.user}
          sub={`Gửi ${formatRelative(r.createdAt)}`}
        >
          <Button
            size='sm'
            disabled={accept.isPending}
            onClick={() =>
              accept.mutate(r.id, {
                onError,
                onSuccess: () =>
                  toast.success(`Đã kết bạn với ${r.user.fullName}.`),
              })
            }
          >
            <CheckIcon /> Nhận
          </Button>
          {/* Declining is silent: the sender is not told (UC-02-0005). */}
          <Button
            size='sm'
            variant='outline'
            disabled={decline.isPending}
            onClick={() => decline.mutate(r.id, { onError })}
          >
            Từ chối
          </Button>
        </Person>
      ))}
    </Rows>
  );
}
