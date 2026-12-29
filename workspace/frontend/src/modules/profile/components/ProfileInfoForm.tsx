'use client';

import type { ProfileInfoInput } from '@/modules/profile/types';

import { useRef } from 'react';
import { useForm } from 'react-hook-form';

import { toast } from 'sonner';
import { zodResolver } from '@hookform/resolvers/zod';

import { ApiError } from '@/shared/lib/api';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { LegalLink } from '@/shared/components/LegalLink';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { profileInfoSchema } from '@/modules/profile/validators';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import {
  useRemoveAvatar,
  useUpdateProfile,
  useReplaceAvatar,
} from '@/modules/profile/services/profile.query';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
  FormDescription,
} from '@/shared/components/ui/form';

/**
 * UC-02-0002: display name, tên tài khoản and phone are editable. The email
 * is the sign-in identity. Gin stores the display name and phone; the username
 * is derived from the email for now. The avatar goes to PUT /me/avatar.
 */
export function ProfileInfoForm() {
  const user = useCurrentUser();
  const update = useUpdateProfile();
  const avatar = useReplaceAvatar();
  const removeAvatar = useRemoveAvatar();
  const fileInput = useRef<HTMLInputElement>(null);

  const onPickAvatar = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file) return;
    avatar.mutate(file, {
      onSuccess: () => toast.success('Đã cập nhật ảnh đại diện.'),
      onError: error => toast.error(ApiError.from(error).message),
    });
  };

  const form = useForm<ProfileInfoInput>({
    resolver: zodResolver(profileInfoSchema),
    defaultValues: {
      phone: user.phone ?? '',
      fullName: user.fullName,
      username: user.username,
    },
  });

  const onSubmit = (input: ProfileInfoInput) =>
    update.mutate(input, {
      onSuccess: saved => {
        form.reset({
          phone: saved.phone ?? '',
          fullName: saved.fullName,
          username: saved.username,
        });
        toast.success('Đã lưu thông tin cá nhân.');
      },
      onError: error => {
        // Gin names the field display_name; the form calls it fullName.
        const { details } = ApiError.from(error);
        if (details.displayName) {
          form.setError('fullName', { message: details.displayName[0] });
        } else if (details.phone) {
          form.setError('phone', { message: details.phone[0] });
        } else {
          toast.error(ApiError.from(error).message);
        }
      },
    });

  return (
    <section className='max-w-xl rounded-xl border bg-card p-6 shadow-card'>
      <h1 className='mb-5 text-2xl font-bold tracking-[-0.02em]'>
        Thông tin cá nhân
      </h1>
      <div className='mb-6 flex items-center gap-4 border-b pb-6'>
        <UserAvatar size='xl' user={user} />
        <div className='space-y-2'>
          <div className='flex gap-2'>
            <Button
              size='sm'
              type='button'
              variant='outline'
              disabled={avatar.isPending}
              onClick={() => fileInput.current?.click()}
            >
              Đổi ảnh
            </Button>
            {user.avatarUrl && (
              <Button
                size='sm'
                type='button'
                variant='ghost'
                disabled={removeAvatar.isPending}
                onClick={() => removeAvatar.mutate()}
              >
                Xóa ảnh
              </Button>
            )}
          </div>
          <input
            hidden
            type='file'
            ref={fileInput}
            onChange={onPickAvatar}
            accept='image/jpeg,image/png,image/webp'
          />
          <p className='text-sm text-muted-foreground'>
            JPG, PNG hoặc WebP, tối đa 5 MB. Ảnh và tên hiển thị được các thành
            viên cùng chuyến đi nhìn thấy.
          </p>
        </div>
      </div>

      <Form {...form}>
        <form
          noValidate
          className='space-y-5'
          onSubmit={form.handleSubmit(onSubmit)}
        >
          <FormField
            name='fullName'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Họ và tên</FormLabel>
                <FormControl>
                  <Input {...field} autoComplete='name' />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            name='username'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Tên tài khoản</FormLabel>
                <FormControl>
                  <div className='flex h-12 items-center rounded-md border border-input bg-muted/50 text-muted-foreground'>
                    <span className='pl-3.5 text-muted-foreground'>@</span>
                    <input
                      {...field}
                      readOnly
                      maxLength={30}
                      spellCheck={false}
                      autoCapitalize='none'
                      autoComplete='username'
                      className='h-full min-w-0 flex-1 cursor-not-allowed bg-transparent pr-3.5 pl-0.5 outline-none'
                      onChange={e =>
                        field.onChange(e.target.value.toLowerCase())
                      }
                    />
                  </div>
                </FormControl>
                <FormDescription>
                  Tạo từ email của bạn, chưa đổi được.
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            name='phone'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Số điện thoại</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    type='tel'
                    autoComplete='tel'
                    placeholder='0912 345 678'
                  />
                </FormControl>
                <FormDescription>
                  Thành viên cùng chuyến đi xem được số này để liên lạc với bạn
                  khi cần. Tìm hiểu thêm trong{' '}
                  <LegalLink doc='privacy' section='ai-thay-gi' />.
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormItem>
            <FormLabel>Email</FormLabel>
            <Input readOnly disabled value={user.email} />
            <FormDescription>
              Email dùng để đăng nhập nên không thể thay đổi.
            </FormDescription>
          </FormItem>
          <Button
            size='lg'
            type='submit'
            disabled={update.isPending || !form.formState.isDirty}
          >
            {update.isPending ? 'Đang lưu…' : 'Lưu thay đổi'}
          </Button>
          <p className='text-[13px] text-muted-foreground'>
            Thay đổi ở đây không ảnh hưởng tới sở thích và yêu cầu cá nhân bạn
            đã khai.
          </p>
        </form>
      </Form>
    </section>
  );
}
