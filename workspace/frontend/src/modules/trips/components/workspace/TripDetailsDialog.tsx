'use client';

import type { GroupRole } from '@/shared/types/domain';
import type { Trip, TripMember, TripInfoInput } from '@/modules/trips/types';

import { useState } from 'react';
import { useForm } from 'react-hook-form';

import { toast } from 'sonner';
import { useRouter } from 'next/navigation';
import { zodResolver } from '@hookform/resolvers/zod';
import { UserPlusIcon, EllipsisVerticalIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { Badge } from '@/shared/components/ui/badge';
import { Input } from '@/shared/components/ui/input';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { tripInfoSchema } from '@/modules/trips/validators';
import { ApiError, applyApiErrorsToForm } from '@/shared/lib/api';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { CoverPicker } from '@/modules/trips/components/CoverPicker';
import { EndTripDialog } from '@/modules/tracking/components/TrackingDialogs';
import {
  Tabs,
  TabsList,
  TabsTrigger,
  TabsContent,
} from '@/shared/components/ui/tabs';
import {
  useFriends,
  useFriendRequests,
  useSendFriendRequest,
} from '@/modules/friends/services/friends.query';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
} from '@/shared/components/ui/form';
import {
  Dialog,
  DialogTitle,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';
import {
  useLeaveTrip,
  useChangeRole,
  useUpdateTrip,
  useArchiveTrip,
  useRemoveMember,
} from '@/modules/trips/services/trips.query';
import {
  DropdownMenu,
  DropdownMenuItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
  DropdownMenuSeparator,
} from '@/shared/components/ui/dropdown-menu';

const ROLE_LABEL: Record<GroupRole, string> = {
  deputy: 'Phó nhóm',
  member: 'Thành viên',
  leader: 'Trưởng nhóm',
};
const DECLARATION_LABEL = {
  none: 'Chưa khai báo',
  draft: 'Khai báo nháp',
  confirmed: 'Đã xác nhận khai báo',
};

type Action =
  | { type: 'leave' }
  | { type: 'archive' }
  | { type: 'remove'; member: TripMember }
  | { type: 'role'; role: GroupRole; member: TripMember };

type Props = {
  trip: Trip;
  open: boolean;
  /** Render the members list as a card (trip screen tab) instead of a dialog. */
  inline?: boolean;
  readOnly: boolean;
  onInvite: () => void;
  members: TripMember[];
  tab: 'info' | 'members';
  onOpenChange: (o: boolean) => void;
  onTabChange: (t: 'info' | 'members') => void;
};

/**
 * Thông tin + Thành viên of a trip (UC-03-0001/0002/0003/0004/0005/0006).
 * Who can do what is checked here for the buttons and again by the server.
 */
export function TripDetailsDialog({
  tab,
  trip,
  open,
  inline,
  members,
  readOnly,
  onInvite,
  onTabChange,
  onOpenChange,
}: Props) {
  const router = useRouter();
  const me = useCurrentUser();
  const remove = useRemoveMember(trip.id);
  const role = useChangeRole(trip.id);
  const leave = useLeaveTrip(trip.id);
  const archive = useArchiveTrip(trip.id);
  const [action, setAction] = useState<null | Action>(null);
  const [ending, setEnding] = useState(false);
  const [error, setError] = useState<null | string>(null);

  const myRole = trip.myRole;
  const canManage = myRole !== 'member' && !readOnly;

  const close = () => {
    setAction(null);
    setError(null);
  };
  const fail = (e: unknown) => setError(ApiError.from(e).message);

  const confirm = () => {
    if (!action) return;
    if (action.type === 'remove') {
      remove.mutate(action.member.user.id, {
        onError: fail,
        onSuccess: () => {
          toast.success(
            `Đã loại ${action.member.user.fullName} khỏi chuyến đi.`
          );
          close();
        },
      });
    } else if (action.type === 'role') {
      role.mutate(
        { role: action.role, userId: action.member.user.id },
        {
          onError: fail,
          onSuccess: () => {
            toast.success('Đã đổi vai trò.');
            close();
          },
        }
      );
    } else if (action.type === 'leave') {
      leave.mutate(undefined, {
        onError: fail,
        onSuccess: () => toast.success('Bạn đã rời chuyến đi.'),
      });
    } else {
      archive.mutate(undefined, {
        onError: fail,
        onSuccess: () => {
          toast.success('Đã lưu trữ chuyến đi.');
          close();
          onOpenChange(false);
          router.replace(ROUTES.TRIPS.LIST);
        },
      });
    }
  };

  const pending =
    remove.isPending || role.isPending || leave.isPending || archive.isPending;

  const copy: Record<
    Action['type'],
    {
      title: string;
      label: string;
      body: React.ReactNode;
      destructive?: boolean;
    }
  > = {
    archive: {
      label: 'Lưu trữ chuyến đi',
      title: 'Lưu trữ chuyến đi?',
      body: (
        <p>
          Nhóm, hội thoại và sổ chi tiêu chuyển sang chỉ xem và chuyến đi rời
          danh sách đang hoạt động của mọi thành viên. Dữ liệu không bị xóa.
        </p>
      ),
    },
    leave: {
      destructive: true,
      label: 'Rời chuyến đi',
      title: `Rời “${trip.name}”?`,
      body: (
        <p>
          Bạn không còn xem được hội thoại và lịch trình của chuyến đi này, và
          vẫn ở các chuyến đi khác. Khoản chi của bạn vẫn được tính khi quyết
          toán.
        </p>
      ),
    },
    remove: {
      destructive: true,
      label: 'Loại khỏi chuyến đi',
      title: `Loại ${action?.type === 'remove' ? action.member.user.fullName : ''} khỏi chuyến đi?`,
      body: (
        <p>
          Người này không còn xem được hội thoại và lịch trình ngay lập tức, và
          được thông báo. Khoản chi đã ghi vẫn được tính khi quyết toán.
        </p>
      ),
    },
    role: {
      label: 'Xác nhận đổi vai trò',
      title:
        action?.type === 'role' && action.role === 'leader'
          ? 'Chuyển vai trò Trưởng nhóm?'
          : 'Đổi vai trò?',
      body:
        action?.type === 'role' ? (
          <>
            <p>
              {action.member.user.fullName} sẽ trở thành{' '}
              <strong>{ROLE_LABEL[action.role]}</strong>.
              {action.role === 'leader' && ' Bạn sẽ là Phó nhóm.'}
            </p>
            <p>
              Yêu cầu cá nhân của các thành viên vẫn được giữ riêng tư, người
              mới nhận vai trò không xem được.
            </p>
          </>
        ) : null,
    },
  };

  const membersBody = (
    <>
      {error && <FormAlert className='mx-6 mb-3'>{error}</FormAlert>}
      <ul className='divide-y border-y'>
        {members.map(m => (
          <MemberRow
            m={m}
            key={m.user.id}
            myRole={myRole}
            readOnly={readOnly}
            isMe={m.user.id === me.id}
            onRemove={() => {
              setError(null);
              setAction({ member: m, type: 'remove' });
            }}
            onRole={r => {
              setError(null);
              setAction({ role: r, member: m, type: 'role' });
            }}
          />
        ))}
      </ul>
      <div className='space-y-3 px-6 py-4'>
        {canManage && (
          <Button
            variant='outline'
            className='w-full'
            onClick={() => {
              onOpenChange(false);
              onInvite();
            }}
          >
            <UserPlusIcon /> Mời thêm người
          </Button>
        )}
        <p className='text-[13px] text-muted-foreground'>
          Phó nhóm loại được thành viên thường, không loại được Phó nhóm khác
          hay Trưởng nhóm. Chỉ Trưởng nhóm chuyển được vai trò.
        </p>
      </div>
      {!trip.archived && (
        <div className='flex flex-wrap items-center justify-end gap-3 border-t bg-secondary/50 px-6 py-4'>
          <div className='flex gap-2'>
            {myRole === 'leader' && trip.status !== 'ended' && (
              <Button variant='outline' onClick={() => setEnding(true)}>
                Kết thúc chuyến đi
              </Button>
            )}
            {myRole === 'leader' && trip.status === 'ended' && (
              <Button
                variant='outline'
                disabled={!!trip.archiveBlockedReason}
                title={trip.archiveBlockedReason ?? undefined}
                onClick={() => {
                  setError(null);
                  setAction({ type: 'archive' });
                }}
              >
                Lưu trữ
              </Button>
            )}
            <Button
              variant='outline'
              className='border-destructive/40 text-destructive-text'
              onClick={() => {
                setError(null);
                setAction({ type: 'leave' });
              }}
            >
              Rời chuyến đi
            </Button>
          </div>
          {myRole === 'leader' &&
            trip.status === 'ended' &&
            trip.archiveBlockedReason && (
              <p className='w-full text-[13px] text-muted-foreground'>
                Chưa lưu trữ được: {trip.archiveBlockedReason}
              </p>
            )}
        </div>
      )}
    </>
  );

  const actionDialogs = (
    <>
      {action && (
        <ConfirmDialog
          open
          pending={pending}
          onConfirm={confirm}
          title={copy[action.type].title}
          onOpenChange={o => !o && close()}
          confirmLabel={copy[action.type].label}
          destructive={copy[action.type].destructive}
        >
          {copy[action.type].body}
          {error && <FormAlert className='mt-3'>{error}</FormAlert>}
        </ConfirmDialog>
      )}
      <EndTripDialog
        open={ending}
        tripId={trip.id}
        status={trip.status}
        onOpenChange={setEnding}
      />
    </>
  );

  // "Thành viên" tab of the trip screen (frames p2 Thành viên): same content as a card.
  if (inline) {
    return (
      <section className='overflow-hidden rounded-lg border bg-card shadow-card'>
        <header className='flex items-center justify-between gap-3 px-6 py-4'>
          <h2 className='text-lg font-bold'>Thành viên · {members.length}</h2>
          <span className='text-xs text-muted-foreground'>
            Vai trò của bạn: {ROLE_LABEL[myRole]}
          </span>
        </header>
        {membersBody}
        {actionDialogs}
      </section>
    );
  }

  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className='max-h-[92dvh] gap-0 overflow-y-auto p-0 sm:max-w-xl'>
          <DialogHeader className='px-6 pt-5 pb-3'>
            <DialogTitle className='text-xl'>{trip.name}</DialogTitle>
            <DialogDescription>
              Bạn là {ROLE_LABEL[myRole]}
              {trip.archived ? ' · Đã lưu trữ' : ''}
            </DialogDescription>
          </DialogHeader>
          <Tabs
            value={tab}
            onValueChange={v => onTabChange(v as 'info' | 'members')}
          >
            <TabsList className='mx-6 mb-2'>
              <TabsTrigger value='info'>Thông tin</TabsTrigger>
              <TabsTrigger value='members'>
                Thành viên · {members.length}
              </TabsTrigger>
            </TabsList>

            <TabsContent value='info' className='px-6 pb-6'>
              <InfoForm trip={trip} canEdit={canManage} />
            </TabsContent>

            <TabsContent value='members' className='pb-0'>
              {membersBody}
            </TabsContent>
          </Tabs>
        </DialogContent>
      </Dialog>

      {actionDialogs}
    </>
  );
}

function MemberRow({
  m,
  isMe,
  myRole,
  onRole,
  readOnly,
  onRemove,
}: {
  m: TripMember;
  isMe: boolean;
  myRole: GroupRole;
  readOnly: boolean;
  onRemove: () => void;
  onRole: (r: GroupRole) => void;
}) {
  const friends = useFriends();
  const requests = useFriendRequests();
  const send = useSendFriendRequest();

  const isFriend = friends.data?.some(f => f.user.id === m.user.id);
  const requested = requests.data?.sent.some(r => r.user.id === m.user.id);
  const received = requests.data?.received.some(r => r.user.id === m.user.id);

  const canRemove =
    !readOnly &&
    (myRole === 'leader'
      ? m.role !== 'leader'
      : myRole === 'deputy' && m.role === 'member');
  const canRole = !readOnly && myRole === 'leader' && !isMe;
  const canBefriend = !isMe && !isFriend && !requested;
  const hasMenu = canRemove || canRole || canBefriend;

  return (
    <li className='flex items-center gap-3 px-6 py-3'>
      <UserAvatar size='lg' user={m.user} />
      <div className='min-w-0 flex-1'>
        <p className='flex flex-wrap items-center gap-2 font-semibold'>
          {isMe ? 'Bạn' : m.user.fullName}
          <Badge
            size='sm'
            variant={
              m.role === 'leader'
                ? 'warning'
                : m.role === 'deputy'
                  ? 'tint'
                  : 'secondary'
            }
          >
            {ROLE_LABEL[m.role]}
          </Badge>
        </p>
        <p className='text-xs text-muted-foreground'>
          @{m.user.username} · {DECLARATION_LABEL[m.declaration]}
          {isFriend && !isMe && ' · Bạn bè'}
          {requested && ' · Đã gửi lời mời kết bạn'}
        </p>
      </div>
      {hasMenu && (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              size='icon-sm'
              variant='ghost'
              aria-label={`Tùy chọn cho ${m.user.fullName}`}
            >
              <EllipsisVerticalIcon />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align='end'>
            {canBefriend && (
              <DropdownMenuItem
                onSelect={() =>
                  received
                    ? toast.info(
                        'Người này đã gửi lời mời kết bạn cho bạn. Hãy trả lời ở trang Bạn bè.'
                      )
                    : send.mutate(m.user.id, {
                        onError: e => toast.error(ApiError.from(e).message),
                        onSuccess: () =>
                          toast.success(
                            `Đã gửi lời mời kết bạn tới ${m.user.fullName}.`
                          ),
                      })
                }
              >
                Kết bạn
              </DropdownMenuItem>
            )}
            {canRole && (
              <>
                {m.role !== 'leader' && (
                  <DropdownMenuItem onSelect={() => onRole('leader')}>
                    Chuyển Trưởng nhóm cho người này
                  </DropdownMenuItem>
                )}
                {m.role !== 'deputy' && (
                  <DropdownMenuItem onSelect={() => onRole('deputy')}>
                    Đặt làm Phó nhóm
                  </DropdownMenuItem>
                )}
                {m.role !== 'member' && (
                  <DropdownMenuItem onSelect={() => onRole('member')}>
                    Đặt làm thành viên
                  </DropdownMenuItem>
                )}
              </>
            )}
            {canRemove && (
              <>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  onSelect={onRemove}
                  className='text-destructive-text'
                >
                  Loại khỏi chuyến đi
                </DropdownMenuItem>
              </>
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
    </li>
  );
}

function InfoForm({ trip, canEdit }: { trip: Trip; canEdit: boolean }) {
  const update = useUpdateTrip(trip.id);
  // Gin cannot change the days yet, so a real trip shows them read-only.
  const datesLocked = !canEdit || isGinTripId(trip.id);
  const form = useForm<TripInfoInput>({
    resolver: zodResolver(tripInfoSchema),
    values: {
      name: trip.name,
      coverUrl: trip.coverUrl,
      endDate: trip.endDate ?? '',
      description: trip.description,
      startDate: trip.startDate ?? '',
    },
  });

  const onSubmit = (input: TripInfoInput) =>
    update.mutate(input, {
      onError: e => applyApiErrorsToForm(e, form.setError),
      onSuccess: () => toast.success('Đã lưu thông tin chuyến đi.'),
    });

  return (
    <Form {...form}>
      <form
        noValidate
        className='space-y-4'
        onSubmit={form.handleSubmit(onSubmit)}
      >
        <FormField
          name='coverUrl'
          control={form.control}
          render={({ field }) => (
            <FormItem>
              <FormLabel>Ảnh bìa</FormLabel>
              <CoverPicker
                name={trip.name}
                value={field.value}
                disabled={!canEdit}
                onChange={v => field.onChange(v)}
              />
            </FormItem>
          )}
        />
        <FormField
          name='name'
          control={form.control}
          render={({ field }) => (
            <FormItem>
              <FormLabel>Tên chuyến đi</FormLabel>
              <FormControl>
                <Input {...field} maxLength={80} disabled={!canEdit} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <div className='grid grid-cols-2 gap-3'>
          <FormField
            name='startDate'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Ngày đi</FormLabel>
                <FormControl>
                  <Input {...field} type='date' disabled={datesLocked} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            name='endDate'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Ngày về</FormLabel>
                <FormControl>
                  <Input {...field} type='date' disabled={datesLocked} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>
        <FormField
          name='description'
          control={form.control}
          render={({ field }) => (
            <FormItem>
              <FormLabel>Mô tả</FormLabel>
              <FormControl>
                <Textarea {...field} rows={3} disabled={!canEdit} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        {canEdit ? (
          <>
            <p className='text-[13px] text-muted-foreground'>
              Trưởng nhóm và Phó nhóm sửa được.
            </p>
            <Button
              type='submit'
              disabled={update.isPending || !form.formState.isDirty}
            >
              {update.isPending ? 'Đang lưu…' : 'Lưu thay đổi'}
            </Button>
          </>
        ) : (
          <p className='text-[13px] text-muted-foreground'>
            Chỉ Trưởng nhóm và Phó nhóm sửa được thông tin chuyến đi.
          </p>
        )}
      </form>
    </Form>
  );
}
