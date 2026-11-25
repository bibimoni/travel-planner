import type { CurrentUser } from '@/modules/auth/types';

import { useRouter } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { ROUTES } from '@/shared/constants/routes';

import { authApi } from './auth.api';

export const authKeys = {
  me: ['auth', 'me'] as const,
};

export const useMe = () =>
  useQuery({ queryFn: authApi.me, staleTime: Infinity, queryKey: authKeys.me });

/** For pages inside (app): the user is there once the layout has loaded. */
export const useCurrentUser = () => useMe().data as CurrentUser;

const useSetUser = () => {
  const qc = useQueryClient();
  return (user: CurrentUser) => qc.setQueryData(authKeys.me, user);
};

/** Where to go after sign-in: `?next=` wins, then onboarding for new users. */
export const afterSignIn = (user: CurrentUser, next?: null | string) => {
  if (next && next.startsWith('/') && !next.startsWith('//')) return next;
  return user.onboarded ? ROUTES.DASHBOARD : ROUTES.AUTH.WELCOME;
};

export const useLogin = () => {
  const setUser = useSetUser();
  return useMutation({
    onSuccess: setUser,
    mutationFn: authApi.login,
    meta: { skipErrorToast: true },
  });
};

export const useGoogleMockLogin = () => {
  const setUser = useSetUser();
  return useMutation({ onSuccess: setUser, mutationFn: authApi.googleMock });
};

export const useRegister = () =>
  useMutation({ mutationFn: authApi.register, meta: { skipErrorToast: true } });

export const useRegistrationToken = (token: null | string) =>
  useQuery({
    retry: false,
    enabled: !!token,
    queryKey: ['auth', 'registration-token', token],
    queryFn: () => authApi.registrationToken(token!),
  });

export const useCompleteRegistration = () => {
  const setUser = useSetUser();
  return useMutation({
    onSuccess: setUser,
    meta: { skipErrorToast: true },
    mutationFn: authApi.completeRegistration,
  });
};

export const useResendRegistration = () =>
  useMutation({ mutationFn: authApi.resendRegistration });

export const useForgotPassword = () =>
  useMutation({ mutationFn: authApi.forgotPassword });

export const useResetPassword = () =>
  useMutation({ mutationFn: authApi.resetPassword });

export const useCompleteTour = () => {
  const setUser = useSetUser();
  return useMutation({ onSuccess: setUser, mutationFn: authApi.completeTour });
};

export const useLogout = () => {
  const qc = useQueryClient();
  const router = useRouter();
  return useMutation({
    mutationFn: authApi.logout,
    onSettled: () => {
      qc.clear();
      router.replace(ROUTES.AUTH.LOGIN);
    },
  });
};
