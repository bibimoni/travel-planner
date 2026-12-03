'use client';

import type { z } from 'zod';

import { useForm, useWatch } from 'react-hook-form';

import Link from 'next/link';
import { toast } from 'sonner';
import { CircleCheckIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { resetPasswordSchema } from '@/modules/auth/validators/authSchemas';
import {
  useResetPassword,
  useForgotPassword,
} from '@/modules/auth/services/auth.query';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
} from '@/shared/components/ui/form';

import { OtpInput } from './OtpInput';
import { AuthHeading } from './AuthShell';
import { PasswordHint } from './PasswordHint';
import { PasswordInput } from './PasswordInput';
import { BackToLogin } from './ForgotPasswordForm';

type Values = z.infer<typeof resetPasswordSchema>;

/** UC-01-0004 step 2: the e-mailed code, then the new password. */
export function ResetPasswordForm() {
  const router = useRouter();
  const email = useSearchParams().get('email') ?? '';
  const reset = useResetPassword();
  const resend = useForgotPassword();
  const form = useForm<Values>({
    mode: 'onChange',
    resolver: zodResolver(resetPasswordSchema),
    defaultValues: { code: '', password: '', confirmPassword: '' },
  });
  const [password, confirm] = useWatch({
    control: form.control,
    name: ['password', 'confirmPassword'],
  });

  const onSubmit = ({ code, password: pw }: Values) =>
    reset.mutate(
      { code, email, password: pw },
      {
        onSuccess: () => router.push(`${ROUTES.AUTH.LOGIN}?reset=1`),
        onError: error => {
          if (ApiError.from(error).is('CODE_INVALID')) {
            form.setError('code', {
              message: 'Mã OTP chưa đúng, hãy thử lại!',
            });
          }
        },
      }
    );

  const error = reset.error ? ApiError.from(reset.error) : null;
  const expired = error?.is('CODE_EXPIRED');
  const shown =
    error && !error.is('CODE_INVALID') && !Object.keys(error.details).length
      ? error.message
      : null;

  return (
    <>
      <BackToLogin />
      <AuthHeading title='Đặt mật khẩu mới'>
        Nhập mã gồm 6 chữ số đã gửi tới{' '}
        <strong className='text-foreground'>{email}</strong> (có hiệu lực 30
        phút). Hãy kiểm tra cả thư mục Spam.
      </AuthHeading>
      {shown && (
        <FormAlert className='mb-5'>
          {shown}{' '}
          {expired && (
            <Link
              className='font-bold underline'
              href={`${ROUTES.AUTH.FORGOT_PASSWORD}?email=${encodeURIComponent(email)}`}
            >
              Nhận mã mới
            </Link>
          )}
        </FormAlert>
      )}
      <Form {...form}>
        <form
          noValidate
          className='space-y-5'
          onSubmit={form.handleSubmit(onSubmit)}
        >
          <FormField
            name='code'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Mã xác minh</FormLabel>
                <FormControl>
                  <OtpInput
                    autoFocus
                    value={field.value}
                    onChange={field.onChange}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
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
                  <PasswordInput {...field} autoComplete='new-password' />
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
                    <CircleCheckIcon className='size-4' /> Mật khẩu trùng khớp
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
      <p className='mt-5 text-center text-sm text-muted-foreground'>
        Không thấy email?{' '}
        <Button
          variant='link'
          disabled={resend.isPending || !email}
          onClick={() =>
            resend.mutate(
              { email },
              { onSuccess: () => toast.success('Đã gửi mã mới.') }
            )
          }
        >
          Gửi lại mã
        </Button>
      </p>
    </>
  );
}
