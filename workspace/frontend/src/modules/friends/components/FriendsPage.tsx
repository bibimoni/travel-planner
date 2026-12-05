'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { Relation } from '@/modules/friends/types';

import { useState } from 'react';

import { toast } from 'sonner';
import {
  CheckIcon,
  SearchIcon,
  UserPlusIcon,
  UsersRoundIcon,
} from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { formatDm, formatRelative } from '@/shared/lib/format';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { PageHero, heroButton } from '@/shared/components/PageHero';
import {
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
} from '@/shared/components/ui/tabs';
import {
  Dialog,
  DialogTitle,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';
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

type Tab = 'sent' | 'friends' | 'received';

/** UC-02-0004…0007: friends, received and sent requests, and add-friend search. */
export function FriendsPage({ initialTab = 'friends' }: { initialTab?: Tab }) {
  const friends = useFriends();
  const requests = useFriendRequests();
  const [tab, setTab] = useState<Tab>(initialTab);
  const [adding, setAdding] = useState(false);

  const received = requests.data?.received ?? [];
  const sent = requests.data?.sent ?? [];

  return (
    <>
      <PageHero
        title='Bạn bè'
        eyebrow='Bạn đồng hành'
        description='Bạn bè hiện sẵn khi bạn mời người vào chuyến đi. Tìm theo email của họ.'
        actions={
          <Button
            size='lg'
            className={heroButton}
            onClick={() => setAdding(true)}
          >
            <UserPlusIcon /> Thêm bạn
          </Button>
        }
      />
      <div className='container-app max-w-3xl py-8'>
        <Tabs value={tab} onValueChange={v => setTab(v as Tab)}>
          <TabsList className='mb-4'>
            <TabsTrigger value='friends'>
              Bạn bè{friends.data ? ` (${friends.data.length})` : ''}
            </TabsTrigger>
            <TabsTrigger value='received'>
              Lời mời nhận{received.length ? ` (${received.length})` : ''}
            </TabsTrigger>
            <TabsTrigger value='sent'>
              Đã gửi{sent.length ? ` (${sent.length})` : ''}
            </TabsTrigger>
          </TabsList>

          <TabsContent value='friends'>
            <FriendList onAdd={() => setAdding(true)} />
          </TabsContent>
          <TabsContent value='received'>
            <RequestList kind='received' />
          </TabsContent>
          <TabsContent value='sent'>
            <RequestList kind='sent' />
          </TabsContent>
        </Tabs>

        <AddFriendDialog
          open={adding}
          onOpenChange={setAdding}
          onGoReceived={() => {
            setAdding(false);
            setTab('received');
          }}
        />
      </div>
    </>
  );
}

function Row({
  sub,
  user,
  children,
}: {
  sub: string;
  user: UserBrief;
  children: React.ReactNode;
}) {
  return (
    <li className='flex items-center gap-3 px-4 py-3'>
      <UserAvatar size='lg' user={user} />
      <div className='min-w-0 flex-1'>
        <p className='truncate font-semibold'>
          {user.fullName}{' '}
          <span className='font-normal text-muted-foreground'>
            @{user.username}
          </span>
        </p>
        <p className='text-sm text-muted-foreground'>{sub}</p>
      </div>
      <div className='flex shrink-0 items-center gap-2'>{children}</div>
    </li>
  );
}

const List = ({ children }: { children: React.ReactNode }) => (
  <ul className='divide-y overflow-hidden rounded-lg border bg-card shadow-card'>
    {children}
  </ul>
);

function ListSkeleton() {
  return (
    <div className='space-y-2'>
      {[0, 1, 2].map(i => (
        <Skeleton key={i} className='h-16 w-full' />
      ))}
    </div>
  );
}

function FriendList({ onAdd }: { onAdd: () => void }) {
  const { data, isError, refetch, isPending } = useFriends();
  const unfriend = useUnfriend();
  const [target, setTarget] = useState<null | UserBrief>(null);

  if (isPending) return <ListSkeleton />;
  if (isError) {
    return (
      <EmptyState
        title='Chưa tải được danh sách bạn bè'
        action={
          <Button variant='outline' onClick={() => refetch()}>
            Tải lại
          </Button>
        }
      />
    );
  }
  // UC-02-0007 exception: no friends yet, suggest adding some.
  if (!data.length) {
    return (
      <EmptyState
        icon={<UsersRoundIcon />}
        title='Bạn chưa có bạn bè nào'
        description='Thêm bạn để mời nhanh vào chuyến đi. Người được mời vẫn cần chấp nhận lời mời mới vào nhóm.'
        action={
          <Button onClick={onAdd}>
            <UserPlusIcon /> Thêm bạn
          </Button>
        }
      />
    );
  }
  return (
    <>
      <List>
        {data.map(f => (
          <Row
            user={f.user}
            key={f.user.id}
            sub={`Bạn bè từ ${formatDm(f.since)}/${new Date(f.since).getFullYear()}`}
          >
            <Button
              size='sm'
              variant='outline'
              onClick={() => setTarget(f.user)}
            >
              Hủy kết bạn
            </Button>
          </Row>
        ))}
      </List>
      <ConfirmDialog
        destructive
        open={!!target}
        confirmLabel='Hủy kết bạn'
        pending={unfriend.isPending}
        onOpenChange={o => !o && setTarget(null)}
        title={`Hủy kết bạn với ${target?.fullName}?`}
        onConfirm={() =>
          unfriend.mutate(target!.id, {
            onSuccess: () => {
              toast.success('Đã hủy kết bạn.');
              setTarget(null);
            },
          })
        }
      >
        <p>
          Người này không được thông báo. Muốn kết bạn lại, hai bạn cần gửi lời
          mời mới.
        </p>
      </ConfirmDialog>
    </>
  );
}

function RequestList({ kind }: { kind: 'sent' | 'received' }) {
  const { data, isPending } = useFriendRequests();
  const accept = useAcceptFriendRequest();
  const cancel = useCancelFriendRequest();
  const decline = useDeclineFriendRequest();
  const [revoke, setRevoke] = useState<null | { id: string; name: string }>(
    null
  );

  const onError = (e: unknown) => toast.error(ApiError.from(e).message);

  if (isPending) return <ListSkeleton />;
  const items = data?.[kind] ?? [];
  if (!items.length) {
    return (
      <EmptyState
        title={
          kind === 'received'
            ? 'Chưa có lời mời nào gửi tới bạn'
            : 'Bạn chưa gửi lời mời nào'
        }
      />
    );
  }

  return (
    <>
      <List>
        {items.map(r =>
          kind === 'received' ? (
            <Row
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
                <CheckIcon /> Chấp nhận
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
            </Row>
          ) : (
            <Row
              key={r.id}
              user={r.user}
              sub={`Đã gửi ${formatRelative(r.createdAt)}, đang chờ trả lời`}
            >
              <Button
                size='sm'
                variant='outline'
                onClick={() => setRevoke({ id: r.id, name: r.user.fullName })}
              >
                Thu hồi
              </Button>
            </Row>
          )
        )}
      </List>
      <ConfirmDialog
        open={!!revoke}
        confirmLabel='Thu hồi'
        pending={cancel.isPending}
        title='Thu hồi lời mời kết bạn?'
        onOpenChange={o => !o && setRevoke(null)}
        onConfirm={() =>
          cancel.mutate(revoke!.id, {
            onError,
            onSuccess: () => setRevoke(null),
          })
        }
      >
        <p>{revoke?.name} sẽ không còn thấy lời mời này.</p>
      </ConfirmDialog>
    </>
  );
}

const RELATION_LABEL: Partial<Record<Relation, string>> = {
  self: 'Đây là bạn',
  friend: 'Đã là bạn bè',
  request_sent: 'Đã gửi lời mời',
};

export function AddFriendDialog({
  open,
  onOpenChange,
  onGoReceived,
}: {
  open: boolean;
  onGoReceived: () => void;
  onOpenChange: (o: boolean) => void;
}) {
  const [q, setQ] = useState('');
  const search = useUserSearch(q);
  const send = useSendFriendRequest();
  const [note, setNote] = useState<null | string>(null);

  const results = q.trim().length >= 2 ? search.data : undefined;

  return (
    <Dialog
      open={open}
      onOpenChange={o => {
        onOpenChange(o);
        if (!o) {
          setQ('');
          setNote(null);
        }
      }}
    >
      <DialogContent className='sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>Thêm bạn</DialogTitle>
          <DialogDescription>
            Nhập chính xác email mà người đó dùng để đăng ký.
          </DialogDescription>
        </DialogHeader>
        <div className='relative'>
          <SearchIcon className='absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle-foreground' />
          <input
            autoFocus
            value={q}
            aria-label='Tìm bạn'
            placeholder='ban@email.com'
            onChange={e => {
              setQ(e.target.value);
              setNote(null);
            }}
            className='h-11 w-full rounded-md border border-input bg-card pr-3 pl-9 outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
          />
        </div>
        {note && (
          <p
            role='status'
            className='rounded-md bg-primary-tint-soft px-3 py-2 text-sm'
          >
            {note}
          </p>
        )}
        <div className='min-h-24'>
          {results === undefined ? (
            <p className='py-6 text-center text-sm text-muted-foreground'>
              Nhập ít nhất 2 ký tự để tìm.
            </p>
          ) : results.length === 0 ? (
            <p className='py-6 text-center text-sm text-muted-foreground'>
              Không tìm thấy tài khoản nào.
            </p>
          ) : (
            <ul className='divide-y'>
              {results.map(r => (
                <li key={r.user.id} className='flex items-center gap-3 py-2.5'>
                  <UserAvatar user={r.user} />
                  <span className='min-w-0 flex-1'>
                    <span className='block truncate font-semibold'>
                      {r.user.fullName}
                    </span>
                    <span className='block truncate text-xs text-muted-foreground'>
                      {r.email}
                    </span>
                  </span>
                  {r.relation === 'none' ? (
                    <Button
                      size='sm'
                      disabled={send.isPending}
                      onClick={() =>
                        send.mutate(r.user.id, {
                          onError: e => setNote(ApiError.from(e).message),
                          onSuccess: () =>
                            setNote(
                              `Đã gửi lời mời kết bạn tới ${r.user.fullName}.`
                            ),
                        })
                      }
                    >
                      Kết bạn
                    </Button>
                  ) : r.relation === 'request_received' ? (
                    // 4.1: they already invited us, go and answer that one.
                    <Button size='sm' variant='outline' onClick={onGoReceived}>
                      Trả lời lời mời
                    </Button>
                  ) : (
                    <span className='text-sm text-muted-foreground'>
                      {RELATION_LABEL[r.relation]}
                    </span>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
