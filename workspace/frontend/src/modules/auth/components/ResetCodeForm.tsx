'use client';

import type { z } from 'zod';

import { useForm } from 'react-hook-form';

import Link from 'next/link';
import { toast } from 'sonner';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { codeSchema } from '@/modules/auth/validators/authSchemas';
import { saveAcceptedCode } from '@/modules/auth/lib/acceptedCode';
import {
  useCheckResetCode,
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
import { BackToLogin } from './ForgotPasswordForm';

type Values = z.infer<typeof codeSchema>;

/** UC-01-0004 step 2: the e-mailed code; the password page opens only when it is right. */
export function ResetCodeForm() {
  const router = useRouter();
  const email = useSearchParams().get('email') ?? '';
  const check = useCheckResetCode();
  const resend = useForgotPassword();
  const form = useForm<Values>({
    defaultValues: { code: '' },
    resolver: zodResolver(codeSchema),
  });

  const onSubmit = ({ code }: Values) =>
    check.mutate(
      { code, email },
      {
        onSuccess: () => {
          saveAcceptedCode('reset', email, code);
          router.push(
            `${ROUTES.AUTH.FORGOT_PASSWORD_NEW}?email=${encodeURIComponent(email)}`
          );
        },
        onError: error => {
          if (ApiError.from(error).is('CODE_INVALID')) {
            form.setError('code', {
              message: 'Mã OTP chưa đúng, hãy thử lại!',
            });
          }
        },
      }
    );

  const error = check.error ? ApiError.from(check.error) : null;
  const expired = error?.is('CODE_EXPIRED');
  const shown =
    error && !error.is('CODE_INVALID') && !Object.keys(error.details).length
      ? error.message
      : null;

  return (
    <>
      <BackToLogin />
      <AuthHeading title='Nhập mã xác minh'>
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
          <Button
            size='xl'
            type='submit'
            className='w-full'
            disabled={check.isPending || !email}
          >
            {check.isPending ? 'Đang kiểm tra…' : 'Xác nhận mã'}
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
              {
                onSuccess: () => {
                  form.resetField('code');
                  toast.success('Đã gửi mã mới.');
                },
              }
            )
          }
        >
          Gửi lại mã
        </Button>
      </p>
    </>
  );
}
