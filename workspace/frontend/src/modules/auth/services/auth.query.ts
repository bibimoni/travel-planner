import { redirect } from 'next/navigation';
import { useMutation } from '@tanstack/react-query';

import { handleApiError } from '@/shared/lib/api';
import { LoginInput } from '@/modules/auth/types';
import { ROUTES } from '@/shared/constants/routes';

import { login } from './auth.api';

export const useLogin = () => {
  return useMutation({
    mutationFn: (data: LoginInput) => login(data),
    onError: error => {
      handleApiError(error);
    },
    onSuccess: () => {
      redirect(ROUTES.DASHBOARD);
    },
  });
};
