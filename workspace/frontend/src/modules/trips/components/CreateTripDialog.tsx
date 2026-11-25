'use client';

import type { CreateTripInput } from '@/modules/trips/types';

import { useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';

import { CheckIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';

import { cn } from '@/shared/lib/utils';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { applyApiErrorsToForm } from '@/shared/lib/api';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { createTripSchema } from '@/modules/trips/validators';
import { tripsApi } from '@/modules/trips/services/trips.api';
import {
  useTrips,
  useContacts,
  useCreateTrip,
} from '@/modules/trips/services/trips.query';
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

const COVERS = [
  'thap-rua',
  'cau-the-huc',
  'pho-duong-tau',
  'nha-hat-lon',
  'ho-hoan-kiem',
].map(n => `/images/places/${n}.jpg`);

type CreateTripDialogProps = {
  open: boolean;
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
  defaults,
  onOpenChange,
}: CreateTripDialogProps) {
  const create = useCreateTrip();
  const friends = useContacts('');
  const trips = useTrips({});
  const [previousTrip, setPreviousTrip] = useState<string>('');

  const form = useForm<CreateTripInput>({
    resolver: zodResolver(createTripSchema),
    values: {
      inviteeIds: [],
      coverUrl: COVERS[0]!,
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

  // 3.2: pre-select who was in an earlier trip; the user unticks who is not going.
  const pickPreviousTrip = async (tripId: string) => {
    setPreviousTrip(tripId);
    const members = await tripsApi.members(tripId);
    const mine = new Set(friends.data?.map(f => f.id));
    form.setValue(
      'inviteeIds',
      members.map(m => m.user.id).filter(id => mine.has(id)),
      { shouldDirty: true }
    );
  };

  const onSubmit = (input: CreateTripInput) =>
    create.mutate(input, {
      onError: error => applyApiErrorsToForm(error, form.setError),
    });

  const count = invitees.length;
  const previous = trips.data?.items ?? [];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='max-h-[92dvh] gap-0 overflow-y-auto p-0 sm:max-w-xl'>
        <DialogHeader className='border-b px-6 py-4'>
          <DialogTitle className='text-xl'>Tạo chuyến đi mới</DialogTitle>
          <DialogDescription>
            Bạn sẽ là Trưởng nhóm của chuyến đi này.
          </DialogDescription>
        </DialogHeader>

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
                    <FormLabel>Ảnh bìa</FormLabel>
                    <div className='grid grid-cols-5 gap-2'>
                      {COVERS.map(src => (
                        <button
                          key={src}
                          type='button'
                          aria-pressed={field.value === src}
                          onClick={() => field.onChange(src)}
                          className={cn(
                            'relative aspect-[4/3] overflow-hidden rounded-md border-2 transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
                            field.value === src
                              ? 'border-primary'
                              : 'border-transparent opacity-80 hover:opacity-100'
                          )}
                        >
                          {/* eslint-disable-next-line @next/next/no-img-element */}
                          <img
                            alt=''
                            src={src}
                            className='size-full object-cover'
                          />
                          {field.value === src && (
                            <span className='absolute top-1 right-1 grid size-4 place-items-center rounded-full bg-primary text-white'>
                              <CheckIcon className='size-3' />
                            </span>
                          )}
                        </button>
                      ))}
                    </div>
                  </FormItem>
                )}
              />

              <div className='space-y-2.5'>
                <p className='text-sm font-semibold'>
                  Mời bạn bè{' '}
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
                ) : friends.data?.length ? (
                  <div className='flex flex-wrap gap-2'>
                    {friends.data.map(f => {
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
                    Bạn chưa có bạn bè nào. Bạn có thể mời sau bằng liên kết
                    hoặc mã QR.
                  </p>
                )}
                <p className='text-[13px] text-muted-foreground'>
                  Người được chọn nhận lời mời và chỉ vào chuyến đi khi chấp
                  nhận. Bạn có thể mời thêm sau.
                </p>
              </div>
              {create.isError && !Object.keys(create.error.details).length && (
                <FormAlert>
                  {create.error.message} Nội dung bạn nhập vẫn được giữ, hãy thử
                  lại.
                </FormAlert>
              )}
            </div>
            <DialogFooter className='border-t px-6 py-4'>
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
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
