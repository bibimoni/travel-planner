'use client';

import type { UserBrief } from '@/shared/types/domain';
import type { CreateTripInput } from '@/modules/trips/types';

import { useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';

import { zodResolver } from '@hookform/resolvers/zod';

import { cn } from '@/shared/lib/utils';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { applyApiErrorsToForm } from '@/shared/lib/api';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { useMe } from '@/modules/auth/services/auth.query';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { createTripSchema } from '@/modules/trips/validators';
import { tripsApi } from '@/modules/trips/services/trips.api';
import { useFriends } from '@/modules/friends/services/friends.query';
import { useTrips, useCreateTrip } from '@/modules/trips/services/trips.query';
import {
  Select,
  SelectItem,
  SelectValue,
  SelectTrigger,
  SelectContent,
} from '@/shared/components/ui/select';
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
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { CoverPicker } from './CoverPicker';

type CreateTripDialogProps = {
  open: boolean;
  /** Render as the /trips/new page (sitemap "Tạo chuyến đi") instead of a dialog. */
  asPage?: boolean;
  onOpenChange: (open: boolean) => void;
  /** Prefill, e.g. from a reference trip. */
  defaults?: { name?: string; description?: string };
};

/**
 * UC-05-0002 (frame home-create): name (required) and description (optional),
 * and, optionally, invite friends, or invite again people from a previous
 * trip (their roles there are not copied).
 */
export function CreateTripDialog({
  open,
  asPage,
  defaults,
  onOpenChange,
}: CreateTripDialogProps) {
  const create = useCreateTrip();
  const friends = useFriends();
  const trips = useTrips({});
  const me = useMe();
  const [previousTrip, setPreviousTrip] = useState<string>('');
  const [past, setPast] = useState<UserBrief[]>([]);

  const form = useForm<CreateTripInput>({
    resolver: zodResolver(createTripSchema),
    values: {
      endDate: '',
      startDate: '',
      inviteeIds: [],
      coverUrl: null,
      name: defaults?.name ?? '',
      description: defaults?.description ?? '',
    },
  });
  const invitees = useWatch({ name: 'inviteeIds', control: form.control });

  const toggle = (id: string) =>
    form.setValue(
      'inviteeIds',
      invitees.includes(id)
        ? invitees.filter(i => i !== id)
        : [...invitees, id],
      { shouldDirty: true }
    );

  // 2.1: show who was on an earlier trip, friends or not; the user picks.
  const pickPreviousTrip = async (tripId: string) => {
    setPreviousTrip(tripId);
    const members = await tripsApi.members(tripId);
    setPast(members.map(m => m.user));
  };

  const friendUsers = friends.data?.map(f => f.user) ?? [];
  const listed = new Set([me.data?.id, ...friendUsers.map(f => f.id)]);
  const people = [...friendUsers, ...past.filter(p => !listed.has(p.id))];

  const onSubmit = (input: CreateTripInput) =>
    create.mutate(input, {
      onError: error => applyApiErrorsToForm(error, form.setError),
    });

  const count = invitees.length;
  const previous = trips.data?.items ?? [];

  const Footer = asPage ? PageFooter : DialogFooter;
  const formEl = (
    <Form {...form}>
      <form noValidate onSubmit={form.handleSubmit(onSubmit)}>
        <div className='space-y-5 px-6 py-5'>
          <FormField
            name='name'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Tên chuyến đi</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    autoFocus
                    maxLength={80}
                    placeholder='Ví dụ: Hà Nội mùa thu'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <div className='grid gap-4 sm:grid-cols-2'>
            <FormField
              name='startDate'
              control={form.control}
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    Ngày đi{' '}
                    <span className='font-normal text-muted-foreground'>
                      (không bắt buộc)
                    </span>
                  </FormLabel>
                  <FormControl>
                    <Input {...field} type='date' />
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
                  <FormLabel>
                    Ngày về{' '}
                    <span className='font-normal text-muted-foreground'>
                      (không bắt buộc)
                    </span>
                  </FormLabel>
                  <FormControl>
                    <Input {...field} type='date' />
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
                <FormLabel>
                  Mô tả{' '}
                  <span className='font-normal text-muted-foreground'>
                    (không bắt buộc)
                  </span>
                </FormLabel>
                <FormControl>
                  <Textarea
                    {...field}
                    rows={2}
                    placeholder='Ví dụ: đi bộ quanh hồ, ăn tối phố cổ, về trước 22h'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            name='coverUrl'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>
                  Ảnh bìa{' '}
                  <span className='font-normal text-muted-foreground'>
                    (không bắt buộc)
                  </span>
                </FormLabel>
                <CoverPicker
                  value={field.value}
                  onChange={field.onChange}
                  name={form.getValues('name')}
                />
              </FormItem>
            )}
          />

          <div className='space-y-2.5'>
            <p className='text-sm font-semibold'>
              Mời bạn đi cùng{' '}
              <span className='font-normal text-muted-foreground'>
                (không bắt buộc)
              </span>
            </p>
            {previous.length > 0 && (
              <Select value={previousTrip} onValueChange={pickPreviousTrip}>
                <SelectTrigger className='w-full'>
                  <SelectValue placeholder='Mời lại những người từ một chuyến đi trước' />
                </SelectTrigger>
                <SelectContent>
                  {previous.map(t => (
                    <SelectItem key={t.id} value={t.id}>
                      {t.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
            {friends.isPending ? (
              <Skeleton className='h-9 w-full' />
            ) : people.length ? (
              <div className='flex flex-wrap gap-2'>
                {people.map(f => {
                  const on = invitees.includes(f.id);
                  return (
                    <button
                      key={f.id}
                      type='button'
                      aria-pressed={on}
                      onClick={() => toggle(f.id)}
                      className={cn(
                        'inline-flex items-center gap-2 rounded-full border py-1 pr-3 pl-1 text-sm font-medium transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
                        on
                          ? 'border-primary bg-primary text-primary-foreground'
                          : 'border-input bg-card hover:border-primary'
                      )}
                    >
                      <UserAvatar user={f} size='xs' /> {f.fullName}
                    </button>
                  );
                })}
              </div>
            ) : (
              <p className='text-sm text-muted-foreground'>
                Bạn chưa có bạn bè nào. Bạn có thể mời sau bằng liên kết hoặc mã
                QR.
              </p>
            )}
            <p className='text-[13px] text-muted-foreground'>
              Người được chọn nhận lời mời và chỉ vào chuyến đi khi chấp nhận.
              Bạn có thể mời thêm sau.
            </p>
          </div>
          {create.isError && !Object.keys(create.error.details).length && (
            <FormAlert>
              {create.error.message} Nội dung bạn nhập vẫn được giữ, hãy thử
              lại.
            </FormAlert>
          )}
        </div>
        <Footer className='border-t px-6 py-4'>
          <Button
            type='button'
            variant='outline'
            onClick={() => onOpenChange(false)}
          >
            Hủy
          </Button>
          <Button type='submit' disabled={create.isPending}>
            {create.isPending
              ? 'Đang tạo…'
              : count
                ? `Tạo và gửi ${count} lời mời`
                : 'Tạo chuyến đi'}
          </Button>
        </Footer>
      </form>
    </Form>
  );

  if (asPage) {
    return (
      <section className='overflow-hidden rounded-xl border border-border/60 bg-card shadow-card'>
        <header className='border-b px-6 py-4'>
          <h1 className='text-xl font-bold'>Tạo chuyến đi mới</h1>
          <p className='text-sm text-muted-foreground'>
            Bạn sẽ là Trưởng nhóm của chuyến đi này.
          </p>
        </header>
        {formEl}
      </section>
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='max-h-[92dvh] gap-0 overflow-y-auto p-0 sm:max-w-xl'>
        <DialogHeader className='border-b px-6 py-4'>
          <DialogTitle className='text-xl'>Tạo chuyến đi mới</DialogTitle>
          <DialogDescription>
            Bạn sẽ là Trưởng nhóm của chuyến đi này.
          </DialogDescription>
        </DialogHeader>
        {formEl}
      </DialogContent>
    </Dialog>
  );
}

const PageFooter = ({
  children,
  className,
}: {
  className?: string;
  children: React.ReactNode;
}) => <div className={cn('flex justify-end gap-2', className)}>{children}</div>;
