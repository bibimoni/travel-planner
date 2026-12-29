'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { InviteResult } from '@/modules/trips/types';

import { useRef, useState, useEffect } from 'react';

import { toast } from 'sonner';
import {
  CopyIcon,
  LinkIcon,
  CheckIcon,
  QrCodeIcon,
  SearchIcon,
  Share2Icon,
  DownloadIcon,
} from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { cn, foldText } from '@/shared/lib/utils';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { QrCode, qrPngFile } from '@/shared/components/QrCode';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { expiryAt, dateAfter, formatExpiry } from '@/shared/lib/format';
import { useUserSearch } from '@/modules/friends/services/friends.query';
import {
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
} from '@/shared/components/ui/tabs';
import {
  Select,
  SelectItem,
  SelectValue,
  SelectTrigger,
  SelectContent,
} from '@/shared/components/ui/select';
import {
  Dialog,
  DialogTitle,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';
import {
  useTrips,
  useInvite,
  useContacts,
  useLeftTrips,
  useInviteLink,
  useTripMembers,
  useMoveInviteLink,
  useTripInvitations,
  useRevokeInvitation,
  useCreateInviteLink,
  usePreviousTripPeople,
} from '@/modules/trips/services/trips.query';

type Props = {
  open: boolean;
  tripId: string;
  tripName: string;
  tab: 'link' | 'people';
  onOpenChange: (o: boolean) => void;
  onTabChange: (t: 'link' | 'people') => void;
};

/**
 * Invite people (UC-04-0001), share the link and QR (UC-04-0002), and revoke
 * pending account invitations (UC-04-0004); a new link replaces the old one. Invited people still have to accept.
 */
export function InviteDialog({
  tab,
  open,
  tripId,
  tripName,
  onTabChange,
  onOpenChange,
}: Props) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='max-h-[92dvh] grid-cols-[minmax(0,1fr)] gap-0 overflow-y-auto p-0 sm:max-w-lg'>
        <DialogHeader className='px-6 pt-5 pb-3'>
          <DialogTitle className='text-xl'>Mời bạn vào chuyến đi</DialogTitle>
          <DialogDescription>{tripName}</DialogDescription>
        </DialogHeader>
        <Tabs
          value={tab}
          onValueChange={v => onTabChange(v as 'link' | 'people')}
        >
          <TabsList className='mx-6 mb-2'>
            <TabsTrigger value='people'>Chọn người</TabsTrigger>
            <TabsTrigger value='link'>Liên kết chia sẻ</TabsTrigger>
          </TabsList>
          <TabsContent value='people'>
            {open && (
              <PeopleTab tripId={tripId} onGoLink={() => onTabChange('link')} />
            )}
          </TabsContent>
          <TabsContent value='link'>
            {open && tab === 'link' && <LinkTab tripId={tripId} />}
          </TabsContent>
        </Tabs>
        {open && <PendingList tripId={tripId} />}
      </DialogContent>
    </Dialog>
  );
}

function PeopleTab({
  tripId,
  onGoLink,
}: {
  tripId: string;
  onGoLink: () => void;
}) {
  const friends = useContacts('', tripId);
  const members = useTripMembers(tripId);
  const pending = useTripInvitations(tripId);
  const previous = useTrips({});
  const left = useLeftTrips();
  const invite = useInvite(tripId);
  const [q, setQ] = useState('');
  const search = useUserSearch(q);
  const [picked, setPicked] = useState<Record<string, UserBrief>>({});
  const [result, setResult] = useState<null | InviteResult>(null);
  const [error, setError] = useState<null | string>(null);
  const [from, setFrom] = useState('');
  const fromTrip = usePreviousTripPeople(tripId, from);
  const [expiry, setExpiry] = useState(() => dateAfter(7));

  const memberIds = new Set(members.data?.map(m => m.user.id));
  const pendingIds = new Set(
    pending.data?.flatMap(p => p.userIds ?? (p.userId ? [p.userId] : []))
  );
  const stateOf = (id: string) =>
    memberIds.has(id) ? 'member' : pendingIds.has(id) ? 'pending' : null;

  const toggle = (u: UserBrief) =>
    setPicked(p => {
      const next = { ...p };
      if (next[u.id]) delete next[u.id];
      else next[u.id] = u;
      return next;
    });

  const ids = Object.keys(picked);
  // An email looks accounts up; anything else filters the friends by name.
  const searching = /^\S+@\S+$/.test(q.trim());
  const term = foldText(q.trim());
  const shownFriends = friends.data?.filter(f =>
    foldText(f.fullName).includes(term)
  );
  const otherTrips = [
    ...(previous.data?.items.filter(t => t.id !== tripId) ?? []),
    ...(left.data ?? []),
  ];

  const send = () =>
    invite.mutate(
      {
        userIds: ids,
        // Untouched, the server's default of 7 days applies.
        expiresAt: expiry === dateAfter(7) ? undefined : expiryAt(expiry),
      },
      {
        onError: e => setError(ApiError.from(e).message),
        onSuccess: r => {
          setResult({
            ...r,
            invited: r.invited.map(id => picked[id]?.fullName ?? id),
          });
          setPicked({});
          setError(null);
        },
      }
    );

  const renderPerson = (u: UserBrief & { email?: string }, sub?: string) => {
    const state = stateOf(u.id);
    const on = !!picked[u.id];
    return (
      <li key={u.id}>
        <button
          type='button'
          aria-pressed={on}
          disabled={!!state}
          onClick={() => toggle(u)}
          className={cn(
            'flex w-full items-center gap-3 rounded-md px-2 py-2 text-left transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
            state ? 'opacity-60' : 'hover:bg-secondary'
          )}
        >
          <UserAvatar user={u} />
          <span className='min-w-0 flex-1'>
            <span className='block truncate font-semibold'>{u.fullName}</span>
            <span className='block truncate text-xs text-muted-foreground'>
              @{u.username}
              {u.email && <> · {u.email}</>}
            </span>
            {(state || sub) && (
              <span className='block text-xs text-muted-foreground'>
                {state === 'member'
                  ? 'Đã là thành viên'
                  : state === 'pending'
                    ? 'Đã mời, đang chờ trả lời'
                    : sub}
              </span>
            )}
          </span>
          {!state && (
            <span
              aria-hidden
              className={cn(
                'grid size-5 place-items-center rounded border-2',
                on ? 'border-primary bg-primary text-white' : 'border-input'
              )}
            >
              {on && <CheckIcon className='size-3.5' />}
            </span>
          )}
        </button>
      </li>
    );
  };

  return (
    <div className='space-y-4 px-6 pb-4'>
      <div className='relative'>
        <SearchIcon className='absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle-foreground' />
        <input
          value={q}
          onChange={e => setQ(e.target.value)}
          aria-label='Tìm theo email hoặc tên'
          placeholder='Nhập email, hoặc tên để lọc bạn bè'
          className='h-10 w-full rounded-md border border-input bg-card pr-3 pl-9 text-sm outline-none focus-visible:border-brand focus-visible:ring-1 focus-visible:ring-brand'
        />
      </div>

      {searching ? (
        search.data && search.data.length > 0 ? (
          <ul>
            {search.data
              .filter(r => r.relation !== 'self')
              .map(r => renderPerson({ ...r.user, email: r.email }))}
          </ul>
        ) : search.isPending ? (
          <Skeleton className='h-12' />
        ) : (
          // 2.3: no account found, suggest the link.
          <p className='rounded-md bg-secondary px-3 py-3 text-sm'>
            Không có tài khoản nào khớp. Hãy{' '}
            <button
              onClick={onGoLink}
              className='font-bold text-primary underline'
            >
              chia sẻ liên kết mời
            </button>{' '}
            để người đó đăng ký và tham gia.
          </p>
        )
      ) : (
        <>
          {otherTrips.length > 0 && (
            <Select value={from} onValueChange={setFrom}>
              <SelectTrigger className='w-full'>
                <SelectValue placeholder='Mời lại người từ một chuyến đi trước' />
              </SelectTrigger>
              <SelectContent>
                {otherTrips.map(t => (
                  <SelectItem key={t.id} value={t.id}>
                    {t.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          {from && (
            <div>
              <p className='mb-1 text-xs font-bold tracking-[0.05em] text-subtle-foreground uppercase'>
                Từng đi cùng chuyến này
              </p>
              {fromTrip.isPending ? (
                <Skeleton className='h-12' />
              ) : fromTrip.isError ? (
                <FormAlert>{ApiError.from(fromTrip.error).message}</FormAlert>
              ) : (
                <ul>{fromTrip.data.map(u => renderPerson(u))}</ul>
              )}
            </div>
          )}
          <div>
            <p className='mb-1 text-xs font-bold tracking-[0.05em] text-subtle-foreground uppercase'>
              Bạn bè
            </p>
            {friends.isPending ? (
              <Skeleton className='h-12' />
            ) : shownFriends?.length ? (
              <ul>{shownFriends.map(f => renderPerson(f))}</ul>
            ) : (
              <p className='text-sm text-muted-foreground'>
                {friends.data?.length
                  ? 'Không có bạn bè nào khớp. Nhập đủ email để tìm tài khoản khác.'
                  : 'Bạn chưa có bạn bè nào. Tìm theo email hoặc chia sẻ liên kết mời.'}
              </p>
            )}
          </div>
        </>
      )}

      {result && (
        <div
          role='status'
          className='space-y-1 rounded-md bg-primary-tint-soft px-3 py-2 text-sm'
        >
          {result.invited.length > 0 && (
            <p>
              <strong>Đã gửi lời mời:</strong> {result.invited.join(', ')}.
            </p>
          )}
          {result.skipped.map(s => (
            <p key={s.userId} className='text-muted-foreground'>
              {s.name}:{' '}
              {s.reason === 'member'
                ? 'đã là thành viên, bỏ qua'
                : 'đã có lời mời đang chờ, không tạo thêm'}
              .
            </p>
          ))}
        </div>
      )}
      {error && <FormAlert>{error}</FormAlert>}

      <div className='space-y-2 border-t pt-4'>
        <label className='flex items-center justify-between gap-3 text-sm font-semibold'>
          Lời mời hết hạn vào ngày
          <Input
            type='date'
            value={expiry}
            min={dateAfter(1)}
            className='w-auto'
            max={dateAfter(30)}
            onChange={e => setExpiry(e.target.value || dateAfter(7))}
          />
        </label>
        <Button
          onClick={send}
          className='w-full'
          disabled={!ids.length || invite.isPending}
        >
          {invite.isPending
            ? 'Đang gửi…'
            : ids.length
              ? `Gửi lời mời cho ${ids.length} người`
              : 'Chọn người để mời'}
        </Button>
        <p className='text-[13px] text-muted-foreground'>
          Người được mời nhận thông báo và chỉ vào chuyến đi khi chấp nhận.
        </p>
      </div>
    </div>
  );
}

const QR_FILE = 'harmotrek-loi-moi.png';

const saveQr = async (url: string) => {
  try {
    const file = await qrPngFile(url, QR_FILE);
    const href = URL.createObjectURL(file);
    Object.assign(document.createElement('a'), {
      href,
      download: QR_FILE,
    }).click();
    URL.revokeObjectURL(href);
    toast.success('Đã lưu ảnh mã QR.');
  } catch {
    toast.error('Chưa lưu được ảnh mã QR. Hãy thử lại.');
  }
};

/** Device share sheet with the QR image; the link alone when files cannot be shared. */
const shareInvite = async (url: string) => {
  const text = 'Tham gia chuyến đi trên HarmoTrek';
  try {
    const file = await qrPngFile(url, QR_FILE);
    if (navigator.canShare?.({ files: [file] })) {
      await navigator.share({ url, text, files: [file] });
    } else if (navigator.share) {
      await navigator.share({ url, text });
    } else {
      await navigator.clipboard.writeText(url);
      toast.success('Trình duyệt chưa hỗ trợ chia sẻ. Đã sao chép liên kết.');
    }
  } catch (e) {
    if ((e as Error).name !== 'AbortError')
      toast.error('Chưa chia sẻ được. Hãy thử lại.');
  }
};

function LinkTab({ tripId }: { tripId: string }) {
  const link = useInviteLink(tripId);
  const move = useMoveInviteLink(tripId);
  const create = useCreateInviteLink(tripId);
  const [showQr, setShowQr] = useState(false);
  const [confirm, setConfirm] = useState<null | 'new' | 'move'>(null);
  const [expiry, setExpiry] = useState(() => dateAfter(7));

  // 1.1: no working link yet: open one with the default expiry, once.
  const missing =
    link.isFetchedAfterMount && !link.isFetching && link.data === null;
  const opened = useRef(false);
  useEffect(() => {
    if (missing && !opened.current) {
      opened.current = true;
      create.mutate();
    }
  }, [missing, create]);

  const data = link.data ?? create.data;
  if (!data) {
    return (
      <div className='px-6 pb-4'>
        {create.isError ? (
          <FormAlert>
            Chưa tạo được liên kết mời. {ApiError.from(create.error).message}
          </FormAlert>
        ) : (
          <Skeleton className='h-24 w-full' />
        )}
      </div>
    );
  }

  return (
    <div className='space-y-4 px-6 pb-4'>
      <div className='flex items-center gap-2 rounded-md border bg-card p-2 pl-3'>
        <LinkIcon className='size-4 shrink-0 text-muted-foreground' />
        <span className='min-w-0 flex-1 truncate text-sm font-medium'>
          {data.url.replace(/^https?:\/\//, '')}
        </span>
        <Button
          size='sm'
          variant='outline'
          onClick={() =>
            navigator.clipboard
              .writeText(data.url)
              .then(() => toast.success('Đã sao chép liên kết.'))
          }
        >
          <CopyIcon /> Sao chép
        </Button>
      </div>
      <div className='flex items-start gap-3'>
        <p className='flex-1 text-[13px] text-muted-foreground'>
          {formatExpiry(data.expiresAt)} (
          {new Date(data.expiresAt).toLocaleDateString('vi-VN')}). Ai có liên
          kết đều có thể đăng nhập và tham gia chuyến đi.
        </p>
        <Button
          size='xs'
          variant='outline'
          onClick={() => {
            setExpiry(new Date(data.expiresAt).toLocaleDateString('sv-SE'));
            setConfirm('move');
          }}
        >
          Đổi thời hạn
        </Button>
      </div>

      {showQr ? (
        <>
          <div className='mx-auto w-44'>
            <QrCode
              value={data.url}
              className='border'
              label='Mã QR liên kết mời'
            />
          </div>
          <div className='grid grid-cols-2 gap-2'>
            <Button variant='outline' onClick={() => saveQr(data.url)}>
              <DownloadIcon /> Lưu ảnh QR
            </Button>
            <Button variant='outline' onClick={() => shareInvite(data.url)}>
              <Share2Icon /> Chia sẻ
            </Button>
          </div>
        </>
      ) : (
        <Button
          variant='outline'
          className='w-full'
          onClick={() => setShowQr(true)}
        >
          <QrCodeIcon /> Tạo mã QR
        </Button>
      )}

      <Button
        variant='ghost'
        className='w-full'
        onClick={() => setConfirm('new')}
      >
        Tạo liên kết mới
      </Button>

      <ConfirmDialog
        pending={move.isPending}
        open={confirm === 'move'}
        confirmLabel='Lưu thời hạn'
        title='Đổi thời hạn liên kết'
        onOpenChange={o => !o && setConfirm(null)}
        onConfirm={() =>
          move.mutate(expiryAt(expiry), {
            onSuccess: () => setConfirm(null),
            onError: e => toast.error(ApiError.from(e).message),
          })
        }
      >
        <label className='mb-3 block text-sm font-semibold'>
          Ngày hết hạn
          <Input
            type='date'
            value={expiry}
            className='mt-1'
            min={dateAfter(0)}
            max={dateAfter(30)}
            onChange={e => setExpiry(e.target.value || dateAfter(7))}
          />
        </label>
        <p>Liên kết và mã QR giữ nguyên, cả hai cùng theo ngày hết hạn mới.</p>
      </ConfirmDialog>
      <ConfirmDialog
        open={confirm === 'new'}
        pending={create.isPending}
        title='Tạo liên kết mời mới?'
        confirmLabel='Tạo liên kết mới'
        onOpenChange={o => !o && setConfirm(null)}
        onConfirm={() =>
          create.mutate(undefined, {
            onSettled: () => setConfirm(null),
            onError: e => toast.error(ApiError.from(e).message),
          })
        }
      >
        <p>Liên kết và mã QR đang dùng sẽ không còn hiệu lực.</p>
      </ConfirmDialog>
    </div>
  );
}

/** UC-04-0004: invitations still waiting for an answer, with revoke. */
export function PendingList({
  tripId,
  className = 'border-t px-6 py-4',
}: {
  tripId: string;
  className?: string;
}) {
  const invitations = useTripInvitations(tripId);
  // The link is replaced rather than revoked, so only account invitations show.
  const data = invitations.data?.filter(i => i.kind !== 'link');
  const revoke = useRevokeInvitation(tripId);
  const [target, setTarget] = useState<null | { id: string; label: string }>(
    null
  );
  if (!data?.length) return null;

  return (
    <section className={className}>
      <h3 className='mb-2 text-sm font-bold'>
        Lời mời đang chờ · {data.length}
      </h3>
      <ul className='divide-y'>
        {data.map(i => (
          <li key={i.id} className='flex items-center gap-3 py-2 text-sm'>
            <span className='min-w-0 flex-1'>
              <span className='block truncate font-semibold'>{i.label}</span>
              <span className='text-xs text-muted-foreground'>
                {formatExpiry(i.expiresAt)}
                {i.usedCount ? ` · đã dùng ${i.usedCount} lần` : ''}
              </span>
            </span>
            <Button
              size='xs'
              variant='outline'
              onClick={() => setTarget({ id: i.id, label: i.label })}
            >
              Thu hồi
            </Button>
          </li>
        ))}
      </ul>
      <ConfirmDialog
        open={!!target}
        confirmLabel='Thu hồi'
        title='Thu hồi lời mời?'
        pending={revoke.isPending}
        onOpenChange={o => !o && setTarget(null)}
        onConfirm={() =>
          revoke.mutate(target!.id, {
            onSettled: () => setTarget(null),
            onError: e => toast.error(ApiError.from(e).message),
            onSuccess: () => toast.success('Đã thu hồi lời mời.'),
          })
        }
      >
        <p>
          {target?.label} sẽ không chấp nhận được lời mời này nữa. Người đã chấp
          nhận vẫn là thành viên.
        </p>
      </ConfirmDialog>
    </section>
  );
}
