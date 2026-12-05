import type { SignedIn, LoginInput, CurrentUser } from '@/modules/auth/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { ROUTES } from '@/shared/constants/routes';

import { authApi } from './auth.api';
import { writeFlags } from '../lib/localFlags';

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

/** Where to go after sign-in: `?next=` wins, then the preference questions until they are saved or skipped. */
export const afterSignIn = (user: CurrentUser, next?: null | string) => {
  const safeNext =
    next && next.startsWith('/') && !next.startsWith('//') ? next : null;
  // Older terms version: agree again first (UC-01-0002 2.1), then continue.
  if (!user.termsAccepted) {
    return `${ROUTES.TERMS_CONSENT}${safeNext ? `?next=${encodeURIComponent(safeNext)}` : ''}`;
  }
  if (safeNext) return safeNext;
  return user.onboarded ? ROUTES.DASHBOARD : ROUTES.ONBOARDING.STEP(1);
};

/** Accept the new session: cache the user and hand back where to go next. */
const useSignedIn = () => {
  const setUser = useSetUser();
  return (signedIn: SignedIn) => {
    setUser(signedIn.user);
    return signedIn;
  };
};

export const useLogin = () => {
  const onSignedIn = useSignedIn();
  return useMutation({
    onSuccess: onSignedIn,
    meta: { skipErrorToast: true },
    mutationFn: ({ next, ...input }: LoginInput & { next?: null | string }) =>
      authApi.login(input, next),
  });
};

export const useRegister = () =>
  useMutation({ mutationFn: authApi.register, meta: { skipErrorToast: true } });

export const useVerifyRegistration = () => {
  const onSignedIn = useSignedIn();
  return useMutation({
    onSuccess: onSignedIn,
    meta: { skipErrorToast: true },
    mutationFn: authApi.verifyRegistration,
  });
};

export const useForgotPassword = () =>
  useMutation({
    meta: { skipErrorToast: true },
    mutationFn: authApi.forgotPassword,
  });

export const useCheckRegistrationCode = () =>
  useMutation({
    meta: { skipErrorToast: true },
    mutationFn: authApi.checkRegistrationCode,
  });

export const useCheckResetCode = () =>
  useMutation({
    meta: { skipErrorToast: true },
    mutationFn: authApi.checkResetCode,
  });

export const useResetPassword = () =>
  useMutation({
    meta: { skipErrorToast: true },
    mutationFn: authApi.resetPassword,
  });

/** Gin keeps no terms-consent state yet; the web app always sends the current version. */
export const useAcceptTerms = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => qc.getQueryData<CurrentUser>(authKeys.me)!,
  });
};

export const useCompleteTour = () => {
  const setUser = useSetUser();
  const qc = useQueryClient();
  return useMutation({
    onSuccess: setUser,
    mutationFn: async () => {
      const user = qc.getQueryData<CurrentUser>(authKeys.me)!;
      return { ...user, ...writeFlags(user.id, { tourCompleted: true }) };
    },
  });
};

export const useLogout = () =>
  useMutation({
    mutationFn: authApi.logout,
    // A full page load drops every cached query. Clearing the cache while the
    // signed-in pages are still mounted leaves `useCurrentUser()` undefined and they crash.
    onSettled: () => window.location.replace(ROUTES.HOME),
  });
