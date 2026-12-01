'use client';

import type { ProfileInfoInput } from '@/modules/profile/types';

import { useForm } from 'react-hook-form';

import { toast } from 'sonner';
import { zodResolver } from '@hookform/resolvers/zod';

import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { applyApiErrorsToForm } from '@/shared/lib/api';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { profileInfoSchema } from '@/modules/profile/validators';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { useUpdateProfile } from '@/modules/profile/services/profile.query';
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
 * is the sign-in identity. (The mockup has "Đổi ảnh đại diện"; the use case does
 * not, so there is no avatar upload here.)
 */
export function ProfileInfoForm() {
  const user = useCurrentUser();
  const update = useUpdateProfile();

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
      onError: error => applyApiErrorsToForm(error, form.setError),
      onSuccess: saved => {
        form.reset({
          phone: saved.phone ?? '',
          fullName: saved.fullName,
          username: saved.username,
        });
        toast.success('Đã lưu thông tin cá nhân.');
      },
    });

  return (
    <section className='max-w-xl'>
      <h1 className='mb-6 text-[28px] font-bold tracking-[-0.03em]'>
        Thông tin cá nhân
      </h1>
      <div className='mb-6 flex items-center gap-4'>
        <UserAvatar size='xl' user={user} />
        <p className='text-sm text-muted-foreground'>
          Tên hiển thị này được các thành viên cùng chuyến đi nhìn thấy.
        </p>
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
                  <div className='flex h-12 items-center rounded-md border border-input bg-background focus-within:border-brand focus-within:ring-1 focus-within:ring-brand'>
                    <span className='pl-3.5 text-muted-foreground'>@</span>
                    <input
                      {...field}
                      maxLength={30}
                      spellCheck={false}
                      autoCapitalize='none'
                      autoComplete='username'
                      className='h-full min-w-0 flex-1 bg-transparent pr-3.5 pl-0.5 outline-none'
                      onChange={e =>
                        field.onChange(e.target.value.toLowerCase())
                      }
                    />
                  </div>
                </FormControl>
                <FormDescription>
                  Người khác tìm và mời bạn bằng tên này. Duy nhất, 3–30 ký tự:
                  chữ thường không dấu, số, dấu chấm hoặc gạch dưới.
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
                  Chỉ thành viên cùng chuyến đi xem được, để liên lạc khi cần.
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
