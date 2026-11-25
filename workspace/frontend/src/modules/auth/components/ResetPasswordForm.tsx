'use client';

import { useForm, useWatch } from 'react-hook-form';

import { z } from 'zod';
import Link from 'next/link';
import { CircleCheckIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { useResetPassword } from '@/modules/auth/services/auth.query';
import { resetPasswordSchema } from '@/modules/auth/validators/authSchemas';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
} from '@/shared/components/ui/form';

import { AuthHeading } from './AuthShell';
import { PasswordHint } from './PasswordHint';
import { PasswordInput } from './PasswordInput';

type Values = z.infer<typeof resetPasswordSchema>;

/** Frame auth-newpw. */
export function ResetPasswordForm() {
  const router = useRouter();
  const token = useSearchParams().get('token');
  const reset = useResetPassword();
  const form = useForm<Values>({
    mode: 'onChange',
    resolver: zodResolver(resetPasswordSchema),
    defaultValues: { password: '', confirmPassword: '' },
  });
  const [password, confirm] = useWatch({
    control: form.control,
    name: ['password', 'confirmPassword'],
  });

  if (!token) {
    return (
      <FormAlert>
        Liên kết đặt lại mật khẩu không hợp lệ hoặc đã hết hạn. Hãy yêu cầu liên
        kết mới.
      </FormAlert>
    );
  }

  const onSubmit = (v: Values) =>
    reset.mutate(
      { token, ...v },
      { onSuccess: () => router.push(`${ROUTES.AUTH.LOGIN}?reset=1`) }
    );

  // UC-01-0004: expired or used link, ask for a new one (a weak password keeps the link).
  const expired = reset.isError && ApiError.from(reset.error).status === 410;

  return (
    <>
      <AuthHeading title='Đặt mật khẩu mới' />
      {expired && (
        <FormAlert className='mb-5'>
          Liên kết đặt lại mật khẩu không còn hiệu lực.{' '}
          <Link
            className='font-bold underline'
            href={ROUTES.AUTH.FORGOT_PASSWORD}
          >
            Yêu cầu liên kết mới
          </Link>
        </FormAlert>
      )}
      <Form {...form}>
        <form
          noValidate
          className='space-y-5'
          onSubmit={form.handleSubmit(onSubmit)}
        >
          <FormField
            name='password'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <div className='flex items-center gap-1.5'>
                  <FormLabel>Mật khẩu mới</FormLabel>
                  <PasswordHint value={password} />
                </div>
                <FormControl>
                  <PasswordInput
                    {...field}
                    autoFocus
                    autoComplete='new-password'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='confirmPassword'
            render={({ field }) => (
              <FormItem>
                <FormLabel>Nhập lại mật khẩu</FormLabel>
                <FormControl>
                  <PasswordInput {...field} autoComplete='new-password' />
                </FormControl>
                {confirm && confirm === password ? (
                  <p className='flex items-center gap-1.5 text-sm font-medium text-[#15803D]'>
                    <CircleCheckIcon className='size-4' /> Mật khẩu đã khớp
                  </p>
                ) : (
                  <FormMessage />
                )}
              </FormItem>
            )}
          />
          <Button
            size='xl'
            type='submit'
            className='w-full'
            disabled={reset.isPending}
          >
            Lưu mật khẩu mới
          </Button>
        </form>
      </Form>
    </>
  );
}
