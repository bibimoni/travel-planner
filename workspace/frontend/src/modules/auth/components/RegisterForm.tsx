'use client';

import type { RegisterInput } from '@/modules/auth/types';

import { useForm, useWatch } from 'react-hook-form';

import Link from 'next/link';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter, useSearchParams } from 'next/navigation';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { useRegister } from '@/modules/auth/services/auth.query';
import { ApiError, applyApiErrorsToForm } from '@/shared/lib/api';
import {
  registerSchema,
  passwordStrength,
} from '@/modules/auth/validators/authSchemas';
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
import { pendingRegistration } from './pendingRegistration';

const STRENGTH = [
  { label: 'Rất yếu', tip: 'Dùng ít nhất 8 ký tự.' },
  { label: 'Yếu', tip: 'Thêm chữ số và ký tự đặc biệt.' },
  { label: 'Trung bình', tip: 'Thêm chữ in hoa để an toàn hơn.' },
  { label: 'Khá', tip: 'Thêm chữ in hoa để an toàn hơn.' },
  { label: 'Mạnh', tip: 'Mật khẩu tốt.' },
];

/** Frame auth-register (UC-01-0001). */
export function RegisterForm() {
  const router = useRouter();
  const params = useSearchParams();
  const register = useRegister();

  const form = useForm<RegisterInput>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      email: '',
      fullName: '',
      password: '',
      acceptTerms: false as unknown as true,
    },
  });

  const password = useWatch({ name: 'password', control: form.control });
  const strength = passwordStrength(password);

  const onSubmit = (input: RegisterInput) =>
    register.mutate(input, {
      onError: error => applyApiErrorsToForm(error, form.setError),
      onSuccess: result => {
        pendingRegistration.save({ ...result, next: params.get('next') });
        router.push(ROUTES.AUTH.VERIFY);
      },
    });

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
      <AuthDivider label='hoặc' />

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
            name='fullName'
            control={form.control}
            render={({ field }) => (
              <FormItem>
                <FormLabel>Họ và tên</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    autoComplete='name'
                    placeholder='Nguyễn Khánh'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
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
                <FormLabel>Mật khẩu</FormLabel>
                <FormControl>
                  <PasswordInput {...field} autoComplete='new-password' />
                </FormControl>
                {password && (
                  <div className='space-y-1.5'>
                    <div className='flex gap-1'>
                      {[1, 2, 3, 4].map(i => (
                        <span
                          key={i}
                          className={cn(
                            'h-1 flex-1 rounded-full',
                            i <= strength
                              ? strength >= 3
                                ? 'bg-success'
                                : 'bg-warning'
                              : 'bg-border'
                          )}
                        />
                      ))}
                    </div>
                    <p className='text-[13px] text-muted-foreground'>
                      Độ mạnh: {STRENGTH[strength]!.label}.{' '}
                      {STRENGTH[strength]!.tip}
                    </p>
                  </div>
                )}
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
                    <span>
                      Tôi đồng ý với{' '}
                      <a
                        rel='noopener'
                        target='_blank'
                        href={ROUTES.LEGAL.TERMS}
                        className='font-medium text-primary underline-offset-2 hover:underline'
                      >
                        Điều khoản sử dụng
                      </a>{' '}
                      và{' '}
                      <a
                        rel='noopener'
                        target='_blank'
                        href={ROUTES.LEGAL.PRIVACY}
                        className='font-medium text-primary underline-offset-2 hover:underline'
                      >
                        Chính sách quyền riêng tư
                      </a>{' '}
                      của HarmoTrek
                    </span>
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
            {register.isPending ? 'Đang gửi mã…' : 'Gửi mã xác minh'}
          </Button>
          <p className='text-[13px] text-muted-foreground'>
            Tài khoản được tạo sau khi bạn xác minh email. Nếu email này từng
            đăng nhập bằng Google, mật khẩu sẽ được thêm vào tài khoản đó.
          </p>
        </form>
      </Form>
    </>
  );
}
