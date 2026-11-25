import type { CurrentUser } from '@/modules/auth/types';
import type {
  Bank,
  BankAccount,
  BankAccountInput,
  ProfileInfoInput,
} from '@/modules/profile/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { authKeys } from '@/modules/auth/services/auth.query';

export const profileApi = {
  banks: () => api.get<Bank[]>(ENDPOINTS.BANKS),
  bank: () => api.get<null | BankAccount>(ENDPOINTS.USERS.BANK),
  linkGoogle: () => api.put<CurrentUser>(ENDPOINTS.USERS.GOOGLE_LINK),
  unlinkGoogle: () => api.delete<CurrentUser>(ENDPOINTS.USERS.GOOGLE_LINK),
  update: (input: ProfileInfoInput) =>
    api.patch<CurrentUser>(ENDPOINTS.USERS.ME, input),
  saveBank: (input: BankAccountInput) =>
    api.put<BankAccount>(ENDPOINTS.USERS.BANK, input),
  /** `currentPassword` is required unless the account has no password yet. */
  setPassword: (input: { password: string; currentPassword?: string }) =>
    api.put<CurrentUser>(ENDPOINTS.USERS.PASSWORD, input),
};

export const profileKeys = {
  banks: ['banks'] as const,
  bank: ['me', 'bank-account'] as const,
};

const useSetMe = () => {
  const qc = useQueryClient();
  return (user: CurrentUser) => qc.setQueryData(authKeys.me, user);
};

export const useUpdateProfile = () =>
  useMutation({ onSuccess: useSetMe(), mutationFn: profileApi.update });

export const useSetPassword = () =>
  useMutation({
    onSuccess: useSetMe(),
    meta: { skipErrorToast: true },
    mutationFn: profileApi.setPassword,
  });

export const useLinkGoogleMock = () =>
  useMutation({
    onSuccess: useSetMe(),
    meta: { skipErrorToast: true },
    mutationFn: profileApi.linkGoogle,
  });

export const useUnlinkGoogle = () =>
  useMutation({
    onSuccess: useSetMe(),
    meta: { skipErrorToast: true },
    mutationFn: profileApi.unlinkGoogle,
  });

export const useBanks = () =>
  useQuery({
    staleTime: Infinity,
    queryFn: profileApi.banks,
    queryKey: profileKeys.banks,
  });

export const useBankAccount = () =>
  useQuery({ queryFn: profileApi.bank, queryKey: profileKeys.bank });

export const useSaveBankAccount = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: profileApi.saveBank,
    onSuccess: account => qc.setQueryData(profileKeys.bank, account),
  });
};
