import type { CurrentUser } from '@/modules/auth/types';
import type {
  Bank,
  BankAccount,
  DeviceSession,
  BankAccountInput,
  ProfileInfoInput,
} from '@/modules/profile/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { authKeys } from '@/modules/auth/services/auth.query';
import { type Profile, toCurrentUser } from '@/modules/auth/services/auth.api';

export const profileApi = {
  banks: () => api.get<Bank[]>(ENDPOINTS.BANKS),
  bank: () => api.get<null | BankAccount>(ENDPOINTS.USERS.BANK),
  sessions: () => api.get<DeviceSession[]>(ENDPOINTS.USERS.SESSIONS),
  linkGoogle: () => api.put<CurrentUser>(ENDPOINTS.USERS.GOOGLE_LINK),
  endSession: (id: string) => api.delete(ENDPOINTS.USERS.SESSION(id)),
  unlinkGoogle: () => api.delete<CurrentUser>(ENDPOINTS.USERS.GOOGLE_LINK),
  saveBank: (input: BankAccountInput) =>
    api.put<BankAccount>(ENDPOINTS.USERS.BANK, input),
  removeAvatar: async () =>
    toCurrentUser(await api.delete<Profile>(ENDPOINTS.USERS.AVATAR)),
  /** Gin keeps display name and phone; the username comes from the e-mail. */
  update: async ({ phone, fullName }: ProfileInfoInput) =>
    toCurrentUser(
      await api.patch<Profile>(ENDPOINTS.USERS.ME, {
        phone,
        displayName: fullName,
      })
    ),
  /** `currentPassword` is required unless the account has no password yet. */
  setPassword: ({
    password,
    currentPassword,
  }: {
    password: string;
    currentPassword?: string;
  }) =>
    api.post<null>(ENDPOINTS.USERS.PASSWORD, {
      currentPassword,
      newPassword: password,
      passwordConfirmation: password,
    }),
  replaceAvatar: async (file: File) => {
    const form = new FormData();
    form.append('avatar', file);
    return toCurrentUser(
      await api.put<Profile>(ENDPOINTS.USERS.AVATAR, form, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
    );
  },
};

export const profileKeys = {
  banks: ['banks'] as const,
  bank: ['me', 'bank-account'] as const,
  sessions: ['me', 'sessions'] as const,
};

const useSetMe = () => {
  const qc = useQueryClient();
  return (user: CurrentUser) => qc.setQueryData(authKeys.me, user);
};

export const useUpdateProfile = () =>
  useMutation({ onSuccess: useSetMe(), mutationFn: profileApi.update });

export const useReplaceAvatar = () =>
  useMutation({
    onSuccess: useSetMe(),
    meta: { skipErrorToast: true },
    mutationFn: profileApi.replaceAvatar,
  });

export const useRemoveAvatar = () =>
  useMutation({ onSuccess: useSetMe(), mutationFn: profileApi.removeAvatar });

export const useSessions = () =>
  useQuery({ queryFn: profileApi.sessions, queryKey: profileKeys.sessions });

export const useEndSession = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: profileApi.endSession,
    onSuccess: () => qc.invalidateQueries({ queryKey: profileKeys.sessions }),
  });
};

export const useSetPassword = () =>
  useMutation({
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
