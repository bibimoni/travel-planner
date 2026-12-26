'use client';

import type { ForgotPasswordInput } from '@/modules/auth/types';

import { useForm } from 'react-hook-form';

import Link from 'next/link';
import { ArrowLeftIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { useForgotPassword } from '@/modules/auth/services/auth.query';
import { forgotPasswordSchema } from '@/modules/auth/validators/authSchemas';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
} from '@/shared/components/ui/form';

import { AuthHeading } from './AuthShell';

/** Frame auth-forgot (UC-01-0004). */
export function ForgotPasswordForm() {
  const router = useRouter();
  const params = useSearchParams();
  const forgot = useForgotPassword();
  const form = useForm<ForgotPasswordInput>({
    resolver: zodResolver(forgotPasswordSchema),
    defaultValues: { email: params.get('email') ?? '' },
  });

  const onSubmit = (input: ForgotPasswordInput) =>
    forgot.mutate(input, {
      onSuccess: () =>
        router.push(
          `${ROUTES.AUTH.FORGOT_PASSWORD_SENT}?email=${encodeURIComponent(input.email)}`
        ),
    });

  return (
    <>
      <BackToLogin />
      <AuthHeading title='Quên mật khẩu?'>
        Nhập email bạn đã dùng để đăng ký. Chúng tôi sẽ gửi mã xác minh gồm 6
        chữ số, có hiệu lực trong 30 phút.
      </AuthHeading>
      {forgot.error && (
        <FormAlert className='mb-4'>{forgot.error.message}</FormAlert>
      )}
      <Form {...form}>
        <form
          noValidate
          className='space-y-5'
          onSubmit={form.handleSubmit(onSubmit)}
        >
          <FormField
            name='email'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Email</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    autoFocus
                    type='email'
                    autoComplete='email'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <Button
            size='xl'
            type='submit'
            className='w-full'
            disabled={forgot.isPending}
          >
            Gửi liên kết đặt lại mật khẩu
          </Button>
        </form>
      </Form>
    </>
  );
}

export function BackToLogin() {
  return (
    <Link
      href={ROUTES.AUTH.LOGIN}
      className='mb-5 inline-flex items-center gap-1.5 text-sm font-semibold hover:underline'
    >
      <ArrowLeftIcon className='size-4' /> Quay lại đăng nhập
    </Link>
  );
}
