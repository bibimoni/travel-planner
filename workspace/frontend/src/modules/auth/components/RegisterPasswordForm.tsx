'use client';

import type { z } from 'zod';

import { useForm, useWatch } from 'react-hook-form';
import { useState, useEffect, useSyncExternalStore } from 'react';

import Link from 'next/link';
import { ArrowLeftIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { PageLoader } from '@/shared/components/PageLoader';
import { ApiError, applyApiErrorsToForm } from '@/shared/lib/api';
import { clearPending } from '@/modules/auth/lib/pendingRegistration';
import { verifyRegistrationSchema } from '@/modules/auth/validators/authSchemas';
import {
  readAcceptedCode,
  clearAcceptedCode,
} from '@/modules/auth/lib/acceptedCode';
import {
  afterSignIn,
  useVerifyRegistration,
} from '@/modules/auth/services/auth.query';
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
import { PasswordStrength } from './PasswordStrength';

type Values = z.infer<typeof verifyRegistrationSchema>;

const noopSubscribe = () => () => {};

/** Sign-up step 3 (UC-01-0001): only reachable with a code the code page accepted. */
export function RegisterPasswordForm() {
  const router = useRouter();
  const params = useSearchParams();
  const email = params.get('email') ?? '';
  const next = params.get('next');
  const verify = useVerifyRegistration();
  // Set once the account exists: clearing the code must not bounce back to the code page.
  const [done, setDone] = useState(false);
  // undefined = not hydrated yet; null = no accepted code in this tab.
  const code = useSyncExternalStore(
    noopSubscribe,
    () => readAcceptedCode('register', email),
    () => undefined
  );

  const codeStep = `${ROUTES.AUTH.SIGNUP_SENT}?${new URLSearchParams({
    email,
    ...(next ? { next } : {}),
  })}`;

  useEffect(() => {
    if (code === null && !done) {
      router.replace(email ? codeStep : ROUTES.AUTH.SIGNUP);
    }
  }, [code, codeStep, done, email, router]);

  const form = useForm<Values>({
    resolver: zodResolver(verifyRegistrationSchema),
    defaultValues: { password: '', confirmPassword: '' },
  });
  const [password, confirm] = useWatch({
    control: form.control,
    name: ['password', 'confirmPassword'],
  });

  const onSubmit = ({ password: pw }: Values) =>
    verify.mutate(
      { email, code: code!, password: pw },
      {
        onSuccess: ({ user, returnTo }) => {
          setDone(true);
          clearPending();
          clearAcceptedCode('register', email);
          const target = returnTo ?? next;
          router.push(afterSignIn(user, target));
        },
        onError: error => {
          applyApiErrorsToForm(error, form.setError);
          // The code ran out between the two pages: ask for it again.
          const apiError = ApiError.from(error);
          if (apiError.is('CODE_INVALID') || apiError.is('CODE_EXPIRED')) {
            clearAcceptedCode('register', email);
            router.replace(codeStep);
          }
        },
      }
    );

  const error = verify.error ? ApiError.from(verify.error) : null;
  const shown =
    error && !Object.keys(error.details).length ? error.message : null;

  if (!code) return <PageLoader />;

  return (
    <>
      <Link
        href={codeStep}
        className='mb-5 inline-flex items-center gap-1.5 text-sm font-semibold hover:underline'
      >
        <ArrowLeftIcon className='size-4' /> Nhập lại mã
      </Link>
      <AuthHeading title='Đặt mật khẩu'>
        Mã đã đúng. Đặt mật khẩu cho tài khoản{' '}
        <strong className='text-foreground'>{email}</strong>.
      </AuthHeading>

      {shown && (
        <FormAlert className='mb-4'>
          {shown}{' '}
          {error?.is('EMAIL_TAKEN') && (
            <Link
              className='font-bold underline'
              href={`${ROUTES.AUTH.LOGIN}?email=${encodeURIComponent(email)}`}
            >
              Đăng nhập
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
          {/* Hidden username field so password managers save the right account. */}
          <input
            hidden
            readOnly
            type='email'
            value={email}
            autoComplete='username'
          />
          <FormField
            name='password'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <div className='flex items-center gap-1.5'>
                  <FormLabel>Mật khẩu</FormLabel>
                  <PasswordHint value={password} />
                </div>
                <FormControl>
                  <PasswordInput
                    {...field}
                    autoFocus
                    autoComplete='new-password'
                  />
                </FormControl>
                <PasswordStrength value={password} />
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
                  <p className='text-sm font-medium text-[#15803D]'>
                    Mật khẩu trùng khớp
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
            disabled={verify.isPending}
          >
            {verify.isPending ? 'Đang tạo tài khoản…' : 'Tạo tài khoản'}
          </Button>
        </form>
      </Form>
    </>
  );
}
