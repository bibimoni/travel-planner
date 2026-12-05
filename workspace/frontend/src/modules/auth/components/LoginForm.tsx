'use client';

import type { LoginInput } from '@/modules/auth/types';

import { useForm, useWatch } from 'react-hook-form';

import Link from 'next/link';
import { zodResolver } from '@hookform/resolvers/zod';
import { useQueryClient } from '@tanstack/react-query';
import { useRouter, useSearchParams } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { writeFlags } from '@/modules/auth/lib/localFlags';
import { loginSchema } from '@/modules/auth/validators/authSchemas';
import { preferencesApi } from '@/modules/preferences/services/preferences.query';
import {
  authKeys,
  useLogin,
  afterSignIn,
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
import { InviteBanner } from './InviteBanner';
import { PasswordInput } from './PasswordInput';
import { AuthDivider, GoogleButton } from './GoogleButton';

/** Frames auth-login, auth-login-invite, auth-error, auth-reset-ok. */
export function LoginForm() {
  const qc = useQueryClient();
  const router = useRouter();
  const params = useSearchParams();
  const next = params.get('next');
  const invite = params.get('invite');
  const login = useLogin();

  const form = useForm<LoginInput>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      password: '',
      remember: true,
      email: params.get('email') ?? '',
    },
  });

  const onSubmit = (input: LoginInput) =>
    login.mutate(
      { ...input, next },
      {
        onSuccess: async ({ returnTo, user: signedIn }) => {
          let user = signedIn;
          // New browser for someone who already saved or skipped the questions.
          if (!user.onboarded) {
            const answered = await preferencesApi
              .get()
              .then(prefs => !!prefs.respondedAt)
              .catch(() => false);
            if (answered) {
              user = { ...user, ...writeFlags(user.id, { onboarded: true }) };
              qc.setQueryData(authKeys.me, user);
            }
          }
          router.push(afterSignIn(user, returnTo ?? next));
        },
      }
    );

  const email = useWatch({ name: 'email', control: form.control });
  const error = login.error ? ApiError.from(login.error) : null;
  const signupHref = `${ROUTES.AUTH.SIGNUP}${params.size ? `?${params}` : ''}`;
  const forgotHref = `${ROUTES.AUTH.FORGOT_PASSWORD}?email=${encodeURIComponent(email)}`;

  return (
    <>
      {invite && <InviteBanner code={invite} />}
      <AuthHeading title='Chào mừng bạn quay lại'>
        Chưa có tài khoản?{' '}
        <Link
          href={signupHref}
          className='font-bold text-primary hover:underline'
        >
          Đăng ký miễn phí
        </Link>
      </AuthHeading>

      {params.get('reset') === '1' && (
        <FormAlert tone='success' className='mb-5'>
          Đổi mật khẩu thành công. Hãy đăng nhập bằng mật khẩu mới.
        </FormAlert>
      )}

      <GoogleButton />
      <AuthDivider label='hoặc tiếp tục với email' />

      {error && (
        <FormAlert className='mb-4'>
          {error.code === 'INVALID_CREDENTIALS' ? (
            <>
              Email hoặc mật khẩu không đúng. Vui lòng thử lại hoặc{' '}
              <Link href={forgotHref} className='font-bold underline'>
                đặt lại mật khẩu
              </Link>
              .
            </>
          ) : (
            error.message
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
            name='email'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Email</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    type='email'
                    autoComplete='email'
                    placeholder='ban@email.com'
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
                <div className='flex items-center justify-between'>
                  <FormLabel>Mật khẩu</FormLabel>
                  <Link
                    href={forgotHref}
                    className='text-sm font-bold text-primary hover:underline'
                  >
                    Quên mật khẩu?
                  </Link>
                </div>
                <FormControl>
                  <PasswordInput {...field} autoComplete='current-password' />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            name='remember'
            control={form.control}
            render={({ field }) => (
              <FormItem className='flex items-center gap-2.5'>
                <FormControl>
                  <Checkbox
                    checked={field.value}
                    onCheckedChange={v => field.onChange(v === true)}
                  />
                </FormControl>
                <FormLabel className='font-normal text-muted-foreground'>
                  Ghi nhớ đăng nhập
                </FormLabel>
              </FormItem>
            )}
          />
          <Button
            size='xl'
            type='submit'
            className='w-full'
            disabled={login.isPending}
          >
            {login.isPending ? 'Đang đăng nhập…' : 'Đăng nhập'}
          </Button>
        </form>
      </Form>
    </>
  );
}
