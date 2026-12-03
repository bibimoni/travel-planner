'use client';

import type { z } from 'zod';

import { useForm, useWatch } from 'react-hook-form';
import { useState, useEffect, useSyncExternalStore } from 'react';

import Link from 'next/link';
import { toast } from 'sonner';
import { ArrowLeftIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { PageLoader } from '@/shared/components/PageLoader';
import { formatCountdown } from '@/shared/hooks/useCountdown';
import { verifyRegistrationSchema } from '@/modules/auth/validators/authSchemas';
import {
  afterSignIn,
  useRegister,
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
import {
  savePending,
  parsePending,
  clearPending,
  RESEND_AFTER,
  pendingSnapshot,
  subscribePending,
} from '@/modules/auth/lib/pendingRegistration';

import { OtpInput } from './OtpInput';
import { AuthHeading } from './AuthShell';
import { PasswordHint } from './PasswordHint';
import { PasswordInput } from './PasswordInput';
import { PasswordStrength } from './PasswordStrength';

type Values = z.infer<typeof verifyRegistrationSchema>;

/** Sign-up step 2 (UC-01-0001): the code must match before a password can be set. */
export function RegisterVerifyForm() {
  const router = useRouter();
  const params = useSearchParams();
  const email = params.get('email') ?? '';
  const next = params.get('next');
  const verify = useVerifyRegistration();
  const resend = useRegister();
  // undefined = not hydrated yet; null = nothing stored in this browser.
  const stored = useSyncExternalStore(
    subscribePending,
    pendingSnapshot,
    () => undefined
  );
  const pending =
    stored === undefined ? undefined : parsePending(stored, email);
  const [now, setNow] = useState(() => Date.now());
  const left = pending
    ? Math.max(0, RESEND_AFTER - Math.floor((now - pending.sentAt) / 1000))
    : 0;

  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);

  useEffect(() => {
    if (pending !== null) return;
    // No code was requested here (stale link, or the account already exists):
    // go back to step 1, where Gin answers with the real state.
    const q = new URLSearchParams({ email, ...(next ? { next } : {}) });
    router.replace(`${ROUTES.AUTH.SIGNUP}?${q}`);
  }, [pending, email, next, router]);

  const form = useForm<Values>({
    resolver: zodResolver(verifyRegistrationSchema),
    defaultValues: { code: '', password: '', confirmPassword: '' },
  });
  const [password, confirm] = useWatch({
    control: form.control,
    name: ['password', 'confirmPassword'],
  });

  const changeEmailHref = `${ROUTES.AUTH.SIGNUP}?${new URLSearchParams({
    email,
    ...(next ? { next } : {}),
  })}`;

  const onSubmit = ({ code, password: pw }: Values) =>
    verify.mutate(
      { code, email, password: pw },
      {
        onSuccess: ({ user, returnTo }) => {
          clearPending();
          const target = returnTo ?? next;
          router.push(target ? afterSignIn(user, target) : ROUTES.AUTH.WELCOME);
        },
        onError: error => {
          const apiError = ApiError.from(error);
          if (apiError.is('CODE_INVALID')) {
            form.setError('code', {
              message: 'Mã OTP chưa đúng, hãy thử lại!',
            });
          }
        },
      }
    );

  const onResend = () =>
    resend.mutate(
      { next, email, acceptTerms: true },
      {
        onSuccess: () => {
          savePending(email);
          setNow(Date.now());
          form.resetField('code');
          toast.success('Đã gửi mã mới. Mã cũ không còn dùng được.');
        },
      }
    );

  const error = verify.error ? ApiError.from(verify.error) : null;
  const resendError = resend.error ? ApiError.from(resend.error) : null;
  // Expired or used up: Gin dropped the code, so a new one must be sent.
  const expired = error?.is('CODE_EXPIRED');
  const shown = expired
    ? 'Mã đã hết hạn hoặc nhập sai quá số lần cho phép. Hãy gửi mã mới.'
    : error && !error.is('CODE_INVALID') && !Object.keys(error.details).length
      ? error.message
      : resendError?.message;

  if (email && !pending) return <PageLoader />;

  if (!email) {
    return (
      <>
        <AuthHeading title='Thiếu email' />
        <Button asChild size='xl' className='w-full'>
          <Link href={ROUTES.AUTH.SIGNUP}>Quay lại đăng ký</Link>
        </Button>
      </>
    );
  }

  return (
    <>
      <Link
        href={changeEmailHref}
        className='mb-5 inline-flex items-center gap-1.5 text-sm font-semibold hover:underline'
      >
        <ArrowLeftIcon className='size-4' /> Dùng email khác
      </Link>
      <AuthHeading title='Nhập mã xác minh'>
        Chúng tôi đã gửi mã gồm 6 chữ số tới{' '}
        <strong className='text-foreground'>{email}</strong>. Nhập mã rồi đặt
        mật khẩu để tạo tài khoản. Hãy kiểm tra cả thư mục Spam.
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
                  <PasswordInput {...field} autoComplete='new-password' />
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
            disabled={verify.isPending || expired}
          >
            {verify.isPending ? 'Đang tạo tài khoản…' : 'Tạo tài khoản'}
          </Button>
        </form>
      </Form>

      <p className='mt-5 text-center text-sm text-muted-foreground'>
        Không thấy email?{' '}
        {left > 0 && !expired ? (
          <span className='tnum font-semibold'>
            Gửi lại sau {formatCountdown(left)}
          </span>
        ) : (
          <Button variant='link' onClick={onResend} disabled={resend.isPending}>
            Gửi lại mã
          </Button>
        )}
      </p>
    </>
  );
}
