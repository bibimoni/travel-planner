import type {
  Friend,
  FriendRequests,
  UserSearchResult,
} from '@/modules/friends/types';

import {
  useQuery,
  useMutation,
  useQueryClient,
  keepPreviousData,
} from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const friendKeys = {
  list: ['friends'] as const,
  requests: ['friends', 'requests'] as const,
  search: (q: string) => ['friends', 'search', q] as const,
};

export const friendsApi = {
  list: () => api.get<Friend[]>(ENDPOINTS.FRIENDS.LIST),
  cancel: (id: string) => api.delete(ENDPOINTS.FRIENDS.CANCEL(id)),
  requests: () => api.get<FriendRequests>(ENDPOINTS.FRIENDS.REQUESTS),
  accept: (id: string) => api.post<null>(ENDPOINTS.FRIENDS.ACCEPT(id)),
  unfriend: (userId: string) => api.delete(ENDPOINTS.FRIENDS.REMOVE(userId)),
  send: (userId: string) =>
    api.post<{ id: string }>(ENDPOINTS.FRIENDS.REQUESTS, { userId }),
  search: (q: string) =>
    api.get<UserSearchResult[]>(ENDPOINTS.FRIENDS.SEARCH, { params: { q } }),
};

export const useFriends = () =>
  useQuery({ queryFn: friendsApi.list, queryKey: friendKeys.list });

export const useFriendRequests = () =>
  useQuery({ queryFn: friendsApi.requests, queryKey: friendKeys.requests });

/** Search by email or display name; results show name and avatar only (UC-02-0004). */
export const useUserSearch = (q: string) =>
  useQuery({
    enabled: q.trim().length >= 2,
    placeholderData: keepPreviousData,
    queryKey: friendKeys.search(q.trim()),
    queryFn: () => friendsApi.search(q.trim()),
  });

const useRefresh = () => {
  const qc = useQueryClient();
  return () => {
    qc.invalidateQueries({ queryKey: friendKeys.list });
    qc.invalidateQueries({ queryKey: ['contacts'] });
    qc.invalidateQueries({ queryKey: ['notifications'] });
  };
};

const inline = { skipErrorToast: true };

export const useSendFriendRequest = () =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(),
    mutationFn: friendsApi.send,
  });

export const useAcceptFriendRequest = () =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(),
    mutationFn: friendsApi.accept,
  });

/** Decline (recipient, silent) or withdraw (sender). */
export const useCancelFriendRequest = () =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(),
    mutationFn: friendsApi.cancel,
  });

export const useUnfriend = () =>
  useMutation({ onSuccess: useRefresh(), mutationFn: friendsApi.unfriend });
