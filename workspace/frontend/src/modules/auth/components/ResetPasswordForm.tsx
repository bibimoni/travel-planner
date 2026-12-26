'use client';

import type { z } from 'zod';

import { useForm, useWatch } from 'react-hook-form';
import { useState, useEffect, useSyncExternalStore } from 'react';

import { CircleCheckIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { PageLoader } from '@/shared/components/PageLoader';
import { ApiError, applyApiErrorsToForm } from '@/shared/lib/api';
import { useResetPassword } from '@/modules/auth/services/auth.query';
import { resetPasswordSchema } from '@/modules/auth/validators/authSchemas';
import {
  readAcceptedCode,
  clearAcceptedCode,
} from '@/modules/auth/lib/acceptedCode';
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
import { BackToLogin } from './ForgotPasswordForm';

type Values = z.infer<typeof resetPasswordSchema>;

const noopSubscribe = () => () => {};

/** UC-01-0004 step 3: the new password, only after the code page accepted the code. */
export function ResetPasswordForm() {
  const router = useRouter();
  const email = useSearchParams().get('email') ?? '';
  const reset = useResetPassword();
  // Set once the password is saved: clearing the code must not bounce back to the code page.
  const [done, setDone] = useState(false);
  // undefined = not hydrated yet; null = no accepted code in this tab.
  const code = useSyncExternalStore(
    noopSubscribe,
    () => readAcceptedCode('reset', email),
    () => undefined
  );
  const codeStep = `${ROUTES.AUTH.FORGOT_PASSWORD_SENT}?email=${encodeURIComponent(email)}`;

  useEffect(() => {
    if (code === null && !done) {
      router.replace(email ? codeStep : ROUTES.AUTH.FORGOT_PASSWORD);
    }
  }, [code, codeStep, done, email, router]);

  const form = useForm<Values>({
    mode: 'onChange',
    resolver: zodResolver(resetPasswordSchema),
    defaultValues: { password: '', confirmPassword: '' },
  });
  const [password, confirm] = useWatch({
    control: form.control,
    name: ['password', 'confirmPassword'],
  });

  const onSubmit = ({ password: pw }: Values) =>
    reset.mutate(
      { email, code: code!, password: pw },
      {
        onSuccess: () => {
          setDone(true);
          clearAcceptedCode('reset', email);
          router.push(`${ROUTES.AUTH.LOGIN}?reset=1`);
        },
        onError: error => {
          applyApiErrorsToForm(error, form.setError);
          // The code ran out between the two pages: ask for it again.
          const apiError = ApiError.from(error);
          if (apiError.is('CODE_INVALID') || apiError.is('CODE_EXPIRED')) {
            clearAcceptedCode('reset', email);
            router.replace(codeStep);
          }
        },
      }
    );

  const error = reset.error ? ApiError.from(reset.error) : null;
  const shown =
    error && !Object.keys(error.details).length ? error.message : null;

  if (!code) return <PageLoader />;

  return (
    <>
      <BackToLogin />
      <AuthHeading title='Đặt mật khẩu mới'>
        Mã đã đúng. Chọn mật khẩu mới cho tài khoản{' '}
        <strong className='text-foreground'>{email}</strong>.
      </AuthHeading>
      {shown && <FormAlert className='mb-5'>{shown}</FormAlert>}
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
            {reset.isPending ? 'Đang lưu…' : 'Lưu mật khẩu mới'}
          </Button>
        </form>
      </Form>
    </>
  );
}
