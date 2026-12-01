'use client';

import type { RegisterInput } from '@/modules/auth/types';

import { useForm } from 'react-hook-form';

import Link from 'next/link';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { useRegister } from '@/modules/auth/services/auth.query';
import { ApiError, applyApiErrorsToForm } from '@/shared/lib/api';
import { registerSchema } from '@/modules/auth/validators/authSchemas';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
} from '@/shared/components/ui/form';

import { TermsLabel } from './TermsLabel';
import { AuthHeading } from './AuthShell';
import { InviteBanner } from './InviteBanner';
import { AuthDivider, GoogleButton } from './GoogleButton';

type Values = Omit<RegisterInput, 'next'>;

/**
 * Sign-up step 1 (UC-01-0001): email + terms. Gin emails a link; the account
 * is created only after the link is opened and a password is set.
 */
export function RegisterForm() {
  const router = useRouter();
  const params = useSearchParams();
  const register = useRegister();
  const next = params.get('next');

  const form = useForm<Values>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      email: params.get('email') ?? '',
      acceptTerms: false as unknown as true,
    },
  });

  const onSubmit = (input: Values) =>
    register.mutate(
      { ...input, next },
      {
        onError: error => applyApiErrorsToForm(error, form.setError),
        onSuccess: result => {
          const q = new URLSearchParams({
            email: input.email,
            masked: result.maskedEmail,
          });
          if (next) q.set('next', next);
          router.push(`${ROUTES.AUTH.SIGNUP_SENT}?${q}`);
        },
      }
    );

  const error = register.error ? ApiError.from(register.error) : null;
  const invite = params.get('invite');

  return (
    <>
      {invite && <InviteBanner code={invite} />}
      <AuthHeading title='Tạo tài khoản'>
        Đã có tài khoản?{' '}
        <Link
          className='font-bold text-primary hover:underline'
          href={`${ROUTES.AUTH.LOGIN}${params.size ? `?${params}` : ''}`}
        >
          Đăng nhập
        </Link>
      </AuthHeading>

      <GoogleButton label='Đăng ký bằng Google' />
      <AuthDivider label='hoặc đăng ký bằng email' />

      {error && !Object.keys(error.details).length && (
        <FormAlert className='mb-4'>{error.message}</FormAlert>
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
                    placeholder='ban@email.com'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            name='acceptTerms'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <div className='flex items-start gap-2.5'>
                  <FormControl>
                    <Checkbox
                      className='mt-0.5'
                      checked={field.value === true}
                      onCheckedChange={v => field.onChange(v === true)}
                    />
                  </FormControl>
                  <FormLabel className='leading-snug font-normal text-muted-foreground'>
                    <TermsLabel />
                  </FormLabel>
                </div>
                <FormMessage />
              </FormItem>
            )}
          />
          <Button
            size='xl'
            type='submit'
            className='w-full'
            disabled={register.isPending}
          >
            {register.isPending ? 'Đang gửi…' : 'Gửi liên kết đăng ký'}
          </Button>
        </form>
      </Form>
    </>
  );
}
