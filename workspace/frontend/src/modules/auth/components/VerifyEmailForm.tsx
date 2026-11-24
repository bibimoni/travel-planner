'use client';

import { useState, useEffect } from 'react';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { MailIcon, ArrowLeftIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { MOCKING_ENABLED } from '@/app/mock-provider';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import {
  InputOTP,
  InputOTPSlot,
  InputOTPGroup,
} from '@/shared/components/ui/input-otp';
import {
  afterSignIn,
  useResendCode,
  useVerifyEmail,
} from '@/modules/auth/services/auth.query';

import { AuthHeading } from './AuthShell';
import { pendingRegistration } from './pendingRegistration';

const useCountdown = (seconds: number) => {
  const [left, setLeft] = useState(seconds);
  useEffect(() => {
    if (left <= 0) return;
    const t = setTimeout(() => setLeft(l => l - 1), 1000);
    return () => clearTimeout(t);
  }, [left]);
  return [left, setLeft] as const;
};

/** Frame auth-otp (UC-01-0001). */
export function VerifyEmailForm() {
  const router = useRouter();
  const [pending] = useState(() =>
    typeof window === 'undefined' ? null : pendingRegistration.load()
  );
  const [code, setCode] = useState('');
  const [left, setLeft] = useCountdown(pending?.resendAfter ?? 45);
  const verify = useVerifyEmail();
  const resend = useResendCode();

  useEffect(() => {
    if (!pending) router.replace(ROUTES.AUTH.SIGNUP);
  }, [pending, router]);

  if (!pending) return null;

  const submit = (value = code) =>
    verify.mutate(
      { code: value, verificationId: pending.verificationId },
      {
        onSuccess: user => {
          pendingRegistration.clear();
          router.push(pending.next ?? afterSignIn(user));
        },
      }
    );

  const error = verify.error ? ApiError.from(verify.error) : null;

  return (
    <>
      <Link
        href={ROUTES.AUTH.SIGNUP}
        className='mb-5 inline-flex items-center gap-1.5 text-sm font-semibold text-foreground hover:underline'
      >
        <ArrowLeftIcon className='size-4' /> Quay lại
      </Link>
      <div className='mb-5 grid size-16 place-items-center rounded-xl bg-primary-tint text-primary'>
        <MailIcon className='size-7' />
      </div>
      <AuthHeading title='Nhập mã xác minh'>
        Mã gồm 6 chữ số đã được gửi tới{' '}
        <strong className='text-foreground'>{pending.maskedEmail}</strong>. Mã
        có hiệu lực trong {Math.round(pending.expiresIn / 60)} phút.
      </AuthHeading>

      {MOCKING_ENABLED && (
        <FormAlert tone='info' className='mb-4'>
          Bản mock: mã đúng là <strong className='tnum'>482017</strong>.
        </FormAlert>
      )}

      <form
        className='space-y-5'
        onSubmit={e => {
          e.preventDefault();
          submit();
        }}
      >
        <InputOTP
          autoFocus
          value={code}
          maxLength={6}
          onChange={setCode}
          inputMode='numeric'
          containerClassName='w-full'
          aria-label='Mã xác minh 6 số'
          onComplete={(v: string) => submit(v)}
        >
          <InputOTPGroup className='grid w-full grid-cols-6 gap-2'>
            {Array.from({ length: 6 }, (_, i) => (
              <InputOTPSlot
                key={i}
                index={i}
                aria-invalid={!!error}
                className='tnum h-14 w-full rounded-md border border-input bg-card text-xl font-bold first:rounded-md last:rounded-md'
              />
            ))}
          </InputOTPGroup>
        </InputOTP>
        {error && (
          <FormAlert>{error.details.code?.[0] ?? error.message}</FormAlert>
        )}
        <Button
          size='xl'
          type='submit'
          className='w-full'
          disabled={code.length < 6 || verify.isPending}
        >
          {verify.isPending ? 'Đang xác minh…' : 'Xác minh và tạo tài khoản'}
        </Button>
        <p className='text-center text-sm text-muted-foreground'>
          Chưa nhận được mã?{' '}
          {left > 0 ? (
            <span className='tnum font-semibold'>
              Gửi lại sau 00:{String(left).padStart(2, '0')}
            </span>
          ) : (
            <Button
              type='button'
              variant='link'
              disabled={resend.isPending}
              onClick={() =>
                resend.mutate(pending.verificationId, {
                  onSuccess: r => setLeft(r.resendAfter),
                })
              }
            >
              Gửi lại mã
            </Button>
          )}
        </p>
      </form>
    </>
  );
}
