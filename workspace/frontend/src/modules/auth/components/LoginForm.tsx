'use client';

import { useForm, SubmitHandler } from 'react-hook-form';

import { zodResolver } from '@hookform/resolvers/zod';

import { LoginInput } from '@/modules/auth/types';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { useLogin } from '@/modules/auth/services/auth.query';
import ErrorsFormAlert from '@/shared/components/ErrorsFormAlert';
import { loginSchema } from '@/modules/auth/validators/loginSchema';

export function Login() {
  const { mutate } = useLogin();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginInput>({ resolver: zodResolver(loginSchema) });

  const onSubmitLogin: SubmitHandler<LoginInput> = (data: LoginInput) => {
    mutate(data);
  };

  return (
    <form onSubmit={handleSubmit(onSubmitLogin)}>
      <Input
        {...register('email')}
        type='email'
        name='email'
        placeholder='Email'
      />
      {errors.email && <ErrorsFormAlert message={errors.email.message} />}

      <Input
        {...register('password')}
        type='password'
        name='password'
        placeholder='Password'
      />
      {errors.password && <ErrorsFormAlert message={errors.password.message} />}

      <Button type='submit'>Login</Button>
    </form>
  );
}
