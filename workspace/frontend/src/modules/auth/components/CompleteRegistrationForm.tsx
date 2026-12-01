'use client';

import type { z } from 'zod';

import { useEffect } from 'react';
import { useForm, useWatch } from 'react-hook-form';

import Link from 'next/link';
import { MailIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { PageLoader } from '@/shared/components/PageLoader';
import { completeRegistrationSchema } from '@/modules/auth/validators/authSchemas';
import {
  useRegistrationToken,
  useCompleteRegistration,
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

type Values = z.infer<typeof completeRegistrationSchema>;

/**
 * Sign-up step 3, opened from the emailed link (?token=…): set name and
 * password, then the account is created and the user is signed in.
 */
export function CompleteRegistrationForm() {
  const router = useRouter();
  const params = useSearchParams();
  const token = params.get('token');
  const next = params.get('next');
  const link = useRegistrationToken(token);
  const complete = useCompleteRegistration();

  const form = useForm<Values>({
    resolver: zodResolver(completeRegistrationSchema),
    defaultValues: { fullName: '', password: '', confirmPassword: '' },
  });
  const [password, confirm] = useWatch({
    control: form.control,
    name: ['password', 'confirmPassword'],
  });

  // Pre-fill the name when the email already has a Google account.
  const prefillName = link.data?.fullName;
  useEffect(() => {
    if (prefillName) form.setValue('fullName', prefillName);
  }, [prefillName, form]);

  if (!token) return <LinkProblem message='Liên kết đăng ký không hợp lệ.' />;
  if (link.isPending) return <PageLoader />;
  if (link.isError) {
    const error = ApiError.from(link.error);
    return (
      <LinkProblem
        message={error.message}
        signIn={error.code === 'EMAIL_TAKEN'}
      />
    );
  }

  const onSubmit = ({ fullName, password: pw }: Values) =>
    complete.mutate(
      { token, fullName, password: pw },
      { onSuccess: () => router.push(next ?? ROUTES.AUTH.WELCOME) }
    );

  const submitError = complete.error ? ApiError.from(complete.error) : null;

  return (
    <>
      <AuthHeading title='Đặt mật khẩu'>
        Bước cuối để tạo tài khoản HarmoTrek của bạn.
      </AuthHeading>

      <div className='mb-5 flex items-center gap-3 rounded-md border bg-card px-3.5 py-3'>
        <MailIcon className='size-4 text-primary' />
        <div className='min-w-0'>
          <p className='text-xs text-muted-foreground'>Email đã xác minh</p>
          <p className='truncate font-semibold'>{link.data.email}</p>
        </div>
      </div>

      {link.data.hasGoogleAccount && (
        <FormAlert tone='info' className='mb-5'>
          Email này đang đăng nhập bằng Google. Mật khẩu bạn đặt sẽ được thêm
          vào tài khoản đó, bạn có thể đăng nhập bằng cả hai cách.
        </FormAlert>
      )}
      {submitError && (
        <FormAlert className='mb-4'>{submitError.message}</FormAlert>
      )}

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
                  <Input
                    {...field}
                    autoFocus
                    autoComplete='name'
                    placeholder='Nguyễn Khánh'
                    readOnly={link.data.hasGoogleAccount && !!prefillName}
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
            autoComplete='username'
            value={link.data.email}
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
                    Mật khẩu đã khớp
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
            disabled={complete.isPending}
          >
            {complete.isPending ? 'Đang tạo tài khoản…' : 'Tạo tài khoản'}
          </Button>
        </form>
      </Form>
    </>
  );
}

function LinkProblem({
  signIn,
  message,
}: {
  message: string;
  signIn?: boolean;
}) {
  return (
    <>
      <AuthHeading
        title={signIn ? 'Email đã có tài khoản' : 'Liên kết không dùng được'}
      />
      <FormAlert className='mb-5'>{message}</FormAlert>
      {signIn ? (
        <div className='flex flex-col gap-3'>
          <Button asChild size='xl'>
            <Link href={ROUTES.AUTH.LOGIN}>Đăng nhập</Link>
          </Button>
          <Button asChild size='lg' variant='outline'>
            <Link href={ROUTES.AUTH.FORGOT_PASSWORD}>Quên mật khẩu?</Link>
          </Button>
        </div>
      ) : (
        <Button asChild size='xl' className='w-full'>
          <Link href={ROUTES.AUTH.SIGNUP}>Gửi lại liên kết đăng ký</Link>
        </Button>
      )}
    </>
  );
}
