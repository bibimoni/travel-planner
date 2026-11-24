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
  unlinkGoogle: () => api.delete<CurrentUser>(ENDPOINTS.USERS.GOOGLE_LINK),
  update: (input: ProfileInfoInput) =>
    api.patch<CurrentUser>(ENDPOINTS.USERS.ME, input),
  saveBank: (input: BankAccountInput) =>
    api.put<BankAccount>(ENDPOINTS.USERS.BANK, input),
  setPassword: (password: string) =>
    api.put<CurrentUser>(ENDPOINTS.USERS.PASSWORD, { password }),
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
  useMutation({ onSuccess: useSetMe(), mutationFn: profileApi.setPassword });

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
