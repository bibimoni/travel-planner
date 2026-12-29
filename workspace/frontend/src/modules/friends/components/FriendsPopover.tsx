'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { Relation } from '@/modules/friends/types';

import { useState } from 'react';

import { toast } from 'sonner';
import {
  XIcon,
  SendIcon,
  CheckIcon,
  SearchIcon,
  UserPlusIcon,
  ArrowLeftIcon,
  UserCheckIcon,
  UserMinusIcon,
  UsersRoundIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { formatDm, formatRelative } from '@/shared/lib/format';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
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
  useUnfriend,
  useUserSearch,
  useFriendRequests,
  useSendFriendRequest,
  useCancelFriendRequest,
  useAcceptFriendRequest,
  useDeclineFriendRequest,
} from '@/modules/friends/services/friends.query';

export type FriendsTab = 'sent' | 'friends' | 'received';

const TRIGGER_CLASS =
  'relative grid size-10 place-items-center rounded-md text-foreground transition-colors outline-none hover:bg-secondary focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:bg-secondary';

const RELATION_LABEL: Partial<Record<Relation, string>> = {
  self: 'Đây là bạn',
  friend: 'Đã là bạn bè',
  request_sent: 'Đã gửi lời mời',
};

/**
 * Self-contained Friends hub in the header (UC-02-0004…0007):
 * Popover on desktop, bottom Sheet on mobile, with all 3 tabs (friends,
 * received, sent), unfriend/revoke confirmations, and inline email search —
 * no separate /friends page needed.
 */
export function FriendsPopover({
  onTabChange,
  onOpenChange,
  tab: controlledTab,
  open: controlledOpen,
}: {
  open?: boolean;
  tab?: FriendsTab;
  onOpenChange?: (open: boolean) => void;
  onTabChange?: (tab: FriendsTab) => void;
} = {}) {
  const [internalOpen, setInternalOpen] = useState(false);
  const [internalTab, setInternalTab] = useState<FriendsTab>('friends');
  const [adding, setAdding] = useState(false);
  const [unfriendTarget, setUnfriendTarget] = useState<null | UserBrief>(null);
  const [revokeTarget, setRevokeTarget] = useState<null | {
    id: string;
    name: string;
  }>(null);

  const wide = useMediaQuery('(min-width: 640px)');
  const requests = useFriendRequests();
  const unfriend = useUnfriend();
  const cancel = useCancelFriendRequest();

  const open = controlledOpen ?? internalOpen;
  const tab = controlledTab ?? internalTab;

  const setOpen = (next: boolean) => {
    if (!next) setAdding(false);
    if (onOpenChange) onOpenChange(next);
    else setInternalOpen(next);
  };

  const setTab = (next: FriendsTab) => {
    setAdding(false);
    if (onTabChange) onTabChange(next);
    else setInternalTab(next);
  };

  const received = requests.data?.received ?? [];
  const label = received.length
    ? `Bạn bè, ${received.length} lời mời`
    : 'Bạn bè';

  const triggerContent = (
    <>
      <UsersRoundIcon className='size-5' />
      {received.length > 0 && (
        <span className='tnum absolute top-1 right-1 grid h-4 min-w-4 place-items-center rounded-full bg-kinetic px-1 text-[10px] font-bold text-white ring-2 ring-card'>
          {received.length > 99 ? '99+' : received.length}
        </span>
      )}
    </>
  );

  const listClassName = wide
    ? 'max-h-[min(440px,62dvh)] overflow-y-auto'
    : 'flex-1 overflow-y-auto';

  const panel = adding ? (
    <InlineAddFriend
      onBack={() => setAdding(false)}
      onGoReceived={() => setTab('received')}
    />
  ) : (
    <FriendsPanel
      tab={tab}
      onTab={setTab}
      listClassName={listClassName}
      onAdd={() => setAdding(true)}
      onRevoke={req => {
        setOpen(false);
        setRevokeTarget(req);
      }}
      onUnfriend={user => {
        setOpen(false);
        setUnfriendTarget(user);
      }}
    />
  );

  return (
    <>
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
            className='max-h-[84dvh] gap-0 overflow-hidden rounded-t-2xl bg-card p-0'
          >
            <SheetTitle className='sr-only'>Bạn bè</SheetTitle>
            <div
              aria-hidden
              className='mx-auto mt-2.5 mb-1 h-1 w-10 shrink-0 rounded-full bg-border'
            />
            {panel}
          </SheetContent>
        </Sheet>
      )}

      <ConfirmDialog
        destructive
        open={!!unfriendTarget}
        confirmLabel='Hủy kết bạn'
        pending={unfriend.isPending}
        onOpenChange={o => !o && setUnfriendTarget(null)}
        title={`Hủy kết bạn với ${unfriendTarget?.fullName}?`}
        onConfirm={() =>
          unfriend.mutate(unfriendTarget!.id, {
            onSuccess: () => {
              toast.success('Đã hủy kết bạn.');
              setUnfriendTarget(null);
            },
          })
        }
      >
        <p>
          Người này không được thông báo. Muốn kết bạn lại, hai bạn cần gửi lời
          mời mới.
        </p>
      </ConfirmDialog>

      <ConfirmDialog
        open={!!revokeTarget}
        confirmLabel='Thu hồi'
        pending={cancel.isPending}
        title='Thu hồi lời mời kết bạn?'
        onOpenChange={o => !o && setRevokeTarget(null)}
        onConfirm={() =>
          cancel.mutate(revokeTarget!.id, {
            onError: e => toast.error(ApiError.from(e).message),
            onSuccess: () => {
              toast.success('Đã thu hồi lời mời kết bạn.');
              setRevokeTarget(null);
            },
          })
        }
      >
        <p>{revokeTarget?.name} sẽ không còn thấy lời mời này.</p>
      </ConfirmDialog>
    </>
  );
}

function FriendsPanel({
  tab,
  onAdd,
  onTab,
  onRevoke,
  onUnfriend,
  listClassName,
}: {
  tab: FriendsTab;
  onAdd: () => void;
  listClassName: string;
  onTab: (t: FriendsTab) => void;
  onUnfriend: (user: UserBrief) => void;
  onRevoke: (req: { id: string; name: string }) => void;
}) {
  const friends = useFriends();
  const requests = useFriendRequests();
  const received = requests.data?.received ?? [];
  const sent = requests.data?.sent ?? [];

  const tabs: {
    label: string;
    id: FriendsTab;
    count?: number;
    urgent?: boolean;
  }[] = [
    { id: 'friends', label: 'Bạn bè', count: friends.data?.length },
    {
      urgent: true,
      id: 'received',
      label: 'Lời mời',
      count: received.length,
    },
    { id: 'sent', label: 'Đã gửi', count: sent.length },
  ];

  return (
    <div className='flex min-h-0 flex-1 flex-col'>
      <div className='flex items-center justify-between gap-3 border-b bg-card px-4 py-3'>
        <p className='text-[15px] font-bold tracking-[-0.01em] text-foreground'>
          Bạn bè
        </p>
        <Button size='sm' onClick={onAdd} variant='outline'>
          <UserPlusIcon className='size-4' /> Thêm bạn
        </Button>
      </div>

      <div className='border-b bg-card px-3 py-2.5'>
        <div
          role='tablist'
          aria-label='Quản lý bạn bè'
          className='grid grid-cols-3 gap-1 rounded-lg bg-secondary p-0.5'
        >
          {tabs.map(t => {
            const active = tab === t.id;
            return (
              <button
                key={t.id}
                role='tab'
                type='button'
                aria-selected={active}
                onClick={() => onTab(t.id)}
                className={cn(
                  'inline-flex items-center justify-center gap-1.5 rounded-md px-2 py-1.5 text-xs font-semibold transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
                  active
                    ? 'bg-card text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'
                )}
              >
                <span>{t.label}</span>
                {!!t.count && (
                  <span
                    className={cn(
                      'tnum inline-grid h-4 min-w-4 place-items-center rounded-full px-1 text-[10px] font-bold',
                      t.urgent
                        ? 'bg-kinetic text-white'
                        : active
                          ? 'bg-primary-tint text-primary-hover'
                          : 'bg-border/70 text-muted-foreground'
                    )}
                  >
                    {t.count}
                  </span>
                )}
              </button>
            );
          })}
        </div>
      </div>

      {tab === 'friends' && (
        <FriendRows
          onAdd={onAdd}
          onUnfriend={onUnfriend}
          className={listClassName}
        />
      )}
      {tab === 'received' && <ReceivedRows className={listClassName} />}
      {tab === 'sent' && (
        <SentRows onRevoke={onRevoke} className={listClassName} />
      )}
    </div>
  );
}

function InlineAddFriend({
  onBack,
  onGoReceived,
}: {
  onBack: () => void;
  onGoReceived: () => void;
}) {
  const [q, setQ] = useState('');
  const search = useUserSearch(q);
  const send = useSendFriendRequest();
  const [note, setNote] = useState<null | { text: string; tone: 'ok' | 'err' }>(
    null
  );

  const trimmed = q.trim();
  const validEmail = /^\S+@\S+$/.test(trimmed);
  const results = validEmail ? search.data : undefined;

  return (
    <div className='flex min-h-0 flex-1 flex-col'>
      <div className='flex items-center gap-2 border-b bg-card px-3 py-3'>
        <button
          type='button'
          onClick={onBack}
          aria-label='Quay lại danh sách bạn bè'
          className='grid size-8 place-items-center rounded-md text-muted-foreground transition-colors outline-none hover:bg-secondary hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring'
        >
          <ArrowLeftIcon className='size-4' />
        </button>
        <p className='text-[15px] font-bold tracking-[-0.01em] text-foreground'>
          Thêm bạn
        </p>
      </div>

      <div className='space-y-3 p-4'>
        <p className='text-xs text-muted-foreground'>
          Nhập chính xác email mà người đó dùng để đăng ký HarmoTrek.
        </p>
        <div className='relative'>
          <SearchIcon className='pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle-foreground' />
          <input
            autoFocus
            value={q}
            type='email'
            placeholder='ban@email.com'
            aria-label='Tìm bạn theo email'
            onChange={e => {
              setQ(e.target.value);
              setNote(null);
            }}
            className='h-10 w-full rounded-lg border border-input bg-card pr-9 pl-9 text-sm outline-none focus-visible:border-brand focus-visible:ring-2 focus-visible:ring-ring/30'
          />
          {q && (
            <button
              type='button'
              aria-label='Xóa nội dung tìm kiếm'
              onClick={() => {
                setQ('');
                setNote(null);
              }}
              className='absolute top-1/2 right-2 grid size-6 -translate-y-1/2 place-items-center rounded text-subtle-foreground hover:bg-secondary hover:text-foreground'
            >
              <XIcon className='size-3.5' />
            </button>
          )}
        </div>

        {note && (
          <p
            role='status'
            className={cn(
              'rounded-lg border px-3 py-2 text-xs font-medium',
              note.tone === 'ok'
                ? 'border-primary/20 bg-primary-tint-soft text-primary-hover'
                : 'border-destructive/20 bg-destructive-tint text-destructive-text'
            )}
          >
            {note.text}
          </p>
        )}

        <div className='min-h-[156px]'>
          {!trimmed ? (
            <div className='flex flex-col items-center gap-1.5 py-8 text-center text-xs text-muted-foreground'>
              <UserPlusIcon className='size-5 text-subtle-foreground' />
              <p>Nhập địa chỉ email của người bạn muốn kết nối.</p>
            </div>
          ) : !validEmail ? (
            <p className='py-8 text-center text-xs text-muted-foreground'>
              Nhập đầy đủ địa chỉ email, ví dụ{' '}
              <span className='font-medium text-foreground'>ban@email.com</span>
              .
            </p>
          ) : search.isFetching && !results ? (
            <div className='space-y-2 py-2'>
              <Skeleton className='h-12 w-full rounded-lg' />
            </div>
          ) : !results || results.length === 0 ? (
            <p className='py-8 text-center text-sm text-muted-foreground'>
              Không tìm thấy tài khoản nào với email này.
            </p>
          ) : (
            <ul className='divide-y rounded-lg border bg-card'>
              {results.map(r => (
                <li
                  key={r.user.id}
                  className='flex items-center gap-3 px-3 py-2.5'
                >
                  <UserAvatar size='sm' user={r.user} />
                  <div className='min-w-0 flex-1'>
                    <p className='truncate text-sm font-semibold text-foreground'>
                      {r.user.fullName}
                    </p>
                    <p className='truncate text-xs text-muted-foreground'>
                      {r.email}
                    </p>
                  </div>
                  {r.relation === 'none' ? (
                    <Button
                      size='sm'
                      disabled={send.isPending}
                      onClick={() =>
                        send.mutate(r.user.id, {
                          onError: e =>
                            setNote({
                              tone: 'err',
                              text: ApiError.from(e).message,
                            }),
                          onSuccess: () =>
                            setNote({
                              tone: 'ok',
                              text: `Đã gửi lời mời kết bạn tới ${r.user.fullName}.`,
                            }),
                        })
                      }
                    >
                      Kết bạn
                    </Button>
                  ) : r.relation === 'request_received' ? (
                    // 4.1: they already invited us, switch straight to Lời mời.
                    <Button size='sm' variant='outline' onClick={onGoReceived}>
                      Trả lời lời mời
                    </Button>
                  ) : (
                    <span className='shrink-0 rounded-full bg-secondary px-2.5 py-1 text-xs font-medium text-muted-foreground'>
                      {RELATION_LABEL[r.relation]}
                    </span>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  );
}

function ListSkeleton({ className }: { className?: string }) {
  return (
    <div className={cn('divide-y', className)}>
      {[0, 1, 2].map(i => (
        <div key={i} className='flex items-center gap-3 px-4 py-3'>
          <Skeleton className='size-8 shrink-0 rounded-full' />
          <div className='min-w-0 flex-1 space-y-1.5'>
            <Skeleton className='h-3.5 w-2/3' />
            <Skeleton className='h-3 w-1/3' />
          </div>
        </div>
      ))}
    </div>
  );
}

function EmptyPanel({
  icon,
  title,
  action,
  className,
  description,
}: {
  title: string;
  className?: string;
  description?: string;
  icon: React.ReactNode;
  action?: React.ReactNode;
}) {
  return (
    <div
      className={cn(
        'flex flex-col items-center gap-2 px-6 py-10 text-center',
        className
      )}
    >
      <span className='grid size-11 place-items-center rounded-xl bg-secondary text-muted-foreground'>
        {icon}
      </span>
      <p className='mt-1 text-sm font-semibold text-foreground'>{title}</p>
      {description && (
        <p className='max-w-[260px] text-xs leading-relaxed text-muted-foreground'>
          {description}
        </p>
      )}
      {action && <div className='mt-2'>{action}</div>}
    </div>
  );
}

function PersonRow({
  sub,
  user,
  children,
}: {
  sub?: string;
  user: UserBrief;
  children?: React.ReactNode;
}) {
  return (
    <li className='flex items-center gap-3 px-4 py-3 transition-colors hover:bg-secondary/50'>
      <UserAvatar size='sm' user={user} />
      <div className='min-w-0 flex-1'>
        <p className='truncate text-sm font-semibold text-foreground'>
          {user.fullName}
          {user.username && (
            <span className='ml-1 font-normal text-subtle-foreground'>
              @{user.username}
            </span>
          )}
        </p>
        {sub && (
          <p className='tnum truncate text-xs text-subtle-foreground'>{sub}</p>
        )}
      </div>
      {children && (
        <div className='flex shrink-0 items-center gap-1.5'>{children}</div>
      )}
    </li>
  );
}

function FriendRows({
  onAdd,
  className,
  onUnfriend,
}: {
  onAdd: () => void;
  className?: string;
  onUnfriend: (user: UserBrief) => void;
}) {
  const { data, isError, refetch, isPending } = useFriends();
  const [filter, setFilter] = useState('');

  if (isPending) return <ListSkeleton className={className} />;
  if (isError) {
    return (
      <EmptyPanel
        className={className}
        title='Chưa tải được danh sách bạn bè'
        icon={<UsersRoundIcon className='size-5' />}
        action={
          <Button size='sm' variant='outline' onClick={() => refetch()}>
            Tải lại
          </Button>
        }
      />
    );
  }
  if (!data.length) {
    return (
      <EmptyPanel
        className={className}
        title='Bạn chưa có bạn bè nào'
        icon={<UsersRoundIcon className='size-5' />}
        description='Thêm bạn để mời nhanh vào chuyến đi. Người được mời vẫn cần chấp nhận mới vào nhóm.'
        action={
          <Button size='sm' onClick={onAdd}>
            <UserPlusIcon className='size-4' /> Thêm bạn
          </Button>
        }
      />
    );
  }

  const query = filter.trim().toLowerCase();
  const shown = query
    ? data.filter(
        f =>
          f.user.fullName.toLowerCase().includes(query) ||
          f.user.username.toLowerCase().includes(query)
      )
    : data;

  return (
    <div className={className}>
      {data.length >= 5 && (
        <div className='sticky top-0 z-10 border-b bg-card px-3 py-2'>
          <div className='relative'>
            <SearchIcon className='pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-subtle-foreground' />
            <input
              value={filter}
              placeholder='Lọc theo tên…'
              aria-label='Lọc bạn bè theo tên'
              onChange={e => setFilter(e.target.value)}
              className='h-8 w-full rounded-md border border-input bg-background pr-7 pl-8 text-xs outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
            />
            {filter && (
              <button
                type='button'
                aria-label='Xóa bộ lọc'
                onClick={() => setFilter('')}
                className='absolute top-1/2 right-1.5 grid size-5 -translate-y-1/2 place-items-center rounded text-subtle-foreground hover:text-foreground'
              >
                <XIcon className='size-3' />
              </button>
            )}
          </div>
        </div>
      )}

      {shown.length === 0 ? (
        <p className='px-4 py-8 text-center text-sm text-muted-foreground'>
          Không có bạn bè nào khớp với “{filter}”.
        </p>
      ) : (
        <ul className='divide-y'>
          {shown.map(f => (
            <PersonRow
              user={f.user}
              key={f.user.id}
              sub={`Bạn bè từ ${formatDm(f.since)}/${new Date(f.since).getFullYear()}`}
            >
              <button
                type='button'
                title='Hủy kết bạn'
                onClick={() => onUnfriend(f.user)}
                aria-label={`Hủy kết bạn với ${f.user.fullName}`}
                className='grid size-8 place-items-center rounded-md text-subtle-foreground transition-colors outline-none hover:bg-destructive-tint hover:text-destructive-text focus-visible:ring-2 focus-visible:ring-ring'
              >
                <UserMinusIcon className='size-4' />
              </button>
            </PersonRow>
          ))}
        </ul>
      )}
    </div>
  );
}

function ReceivedRows({ className }: { className?: string }) {
  const { data, isError, refetch, isPending } = useFriendRequests();
  const accept = useAcceptFriendRequest();
  const decline = useDeclineFriendRequest();
  const onError = (e: unknown) => toast.error(ApiError.from(e).message);

  if (isPending) return <ListSkeleton className={className} />;
  if (isError) {
    return (
      <EmptyPanel
        className={className}
        title='Chưa tải được lời mời kết bạn'
        icon={<UserCheckIcon className='size-5' />}
        action={
          <Button size='sm' variant='outline' onClick={() => refetch()}>
            Tải lại
          </Button>
        }
      />
    );
  }

  const items = data?.received ?? [];
  if (!items.length) {
    return (
      <EmptyPanel
        className={className}
        title='Chưa có lời mời kết bạn nào'
        icon={<UserCheckIcon className='size-5' />}
        description='Khi ai đó gửi lời mời kết bạn, bạn có thể chấp nhận hoặc từ chối ngay tại đây.'
      />
    );
  }

  return (
    <ul className={cn('divide-y', className)}>
      {items.map(r => {
        const busy =
          (accept.isPending && accept.variables === r.id) ||
          (decline.isPending && decline.variables === r.id);
        return (
          <PersonRow
            key={r.id}
            user={r.user}
            sub={`Gửi ${formatRelative(r.createdAt)}`}
          >
            <Button
              size='xs'
              disabled={busy}
              onClick={() =>
                accept.mutate(r.id, {
                  onError,
                  onSuccess: () =>
                    toast.success(`Đã kết bạn với ${r.user.fullName}.`),
                })
              }
            >
              <CheckIcon className='size-3.5' /> Chấp nhận
            </Button>
            {/* Declining is silent: the sender is not told (UC-02-0005). */}
            <Button
              size='xs'
              disabled={busy}
              variant='outline'
              onClick={() => decline.mutate(r.id, { onError })}
            >
              Từ chối
            </Button>
          </PersonRow>
        );
      })}
    </ul>
  );
}

function SentRows({
  onRevoke,
  className,
}: {
  className?: string;
  onRevoke: (req: { id: string; name: string }) => void;
}) {
  const { data, isError, refetch, isPending } = useFriendRequests();

  if (isPending) return <ListSkeleton className={className} />;
  if (isError) {
    return (
      <EmptyPanel
        className={className}
        title='Chưa tải được lời mời đã gửi'
        icon={<SendIcon className='size-5' />}
        action={
          <Button size='sm' variant='outline' onClick={() => refetch()}>
            Tải lại
          </Button>
        }
      />
    );
  }

  const items = data?.sent ?? [];
  if (!items.length) {
    return (
      <EmptyPanel
        className={className}
        title='Bạn chưa gửi lời mời nào'
        icon={<SendIcon className='size-5' />}
        description='Bấm Thêm bạn để tìm theo email và gửi lời mời kết bạn.'
      />
    );
  }

  return (
    <ul className={cn('divide-y', className)}>
      {items.map(r => (
        <PersonRow
          key={r.id}
          user={r.user}
          sub={`Đã gửi ${formatRelative(r.createdAt)} · Đang chờ`}
        >
          <Button
            size='xs'
            variant='outline'
            onClick={() => onRevoke({ id: r.id, name: r.user.fullName })}
          >
            Thu hồi
          </Button>
        </PersonRow>
      ))}
    </ul>
  );
}
