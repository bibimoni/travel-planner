import type { UserBrief } from '@/shared/types/domain';
import type {
  Relation,
  FriendRequest,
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

/** Gin's `{ id, displayName, avatarUrl }`; the web app also wants a username. */
type WireUser = { id: string; displayName: string; avatarUrl: null | string };

const toBrief = (user: WireUser): UserBrief => ({
  id: user.id,
  username: '',
  avatarUrl: user.avatarUrl,
  fullName: user.displayName,
});

/** Gin keys a request by the other person's id, so that doubles as the request id. */
const toRequest = (r: {
  user: WireUser;
  requestedAt: string;
}): FriendRequest => ({
  id: r.user.id,
  user: toBrief(r.user),
  createdAt: r.requestedAt,
});

export const friendsApi = {
  cancel: (userId: string) => api.delete(ENDPOINTS.FRIENDS.CANCEL(userId)),
  unfriend: (userId: string) => api.delete(ENDPOINTS.FRIENDS.REMOVE(userId)),
  decline: (userId: string) =>
    api.post<null>(ENDPOINTS.FRIENDS.DECLINE(userId)),
  accept: (userId: string) =>
    api.post<unknown>(ENDPOINTS.FRIENDS.ACCEPT(userId)),
  send: (userId: string) =>
    api.post<unknown>(ENDPOINTS.FRIENDS.REQUESTS, { userId }),
  list: async () =>
    (
      await api.get<{ since: string; user: WireUser }[]>(ENDPOINTS.FRIENDS.LIST)
    ).map(f => ({ since: f.since, user: toBrief(f.user) })),
  /** Gin matches the e-mail exactly (case-insensitive) and returns at most 50 people. */
  search: async (q: string): Promise<UserSearchResult[]> =>
    (
      await api.query<{ user: WireUser; relation: Relation }[]>(
        ENDPOINTS.FRIENDS.SEARCH,
        { q }
      )
    ).map(r => ({
      email: q,
      relation: r.relation,
      requestId: r.user.id,
      user: toBrief(r.user),
    })),
  requests: async (): Promise<FriendRequests> => {
    const { sent, received } = await api.get<{
      sent: { user: WireUser; requestedAt: string }[];
      received: { user: WireUser; requestedAt: string }[];
    }>(ENDPOINTS.FRIENDS.REQUESTS);
    return { sent: sent.map(toRequest), received: received.map(toRequest) };
  },
};

export const useFriends = () =>
  useQuery({ queryFn: friendsApi.list, queryKey: friendKeys.list });

export const useFriendRequests = () =>
  useQuery({ queryFn: friendsApi.requests, queryKey: friendKeys.requests });

/** Search by exact email; results show name and avatar only (UC-02-0004). */
export const useUserSearch = (q: string) =>
  useQuery({
    placeholderData: keepPreviousData,
    enabled: /^\S+@\S+$/.test(q.trim()),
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

/** Withdraw a request the current user sent. */
export const useCancelFriendRequest = () =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(),
    mutationFn: friendsApi.cancel,
  });

/** Decline a request the current user received (silent for the sender). */
export const useDeclineFriendRequest = () =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(),
    mutationFn: friendsApi.decline,
  });

export const useUnfriend = () =>
  useMutation({ onSuccess: useRefresh(), mutationFn: friendsApi.unfriend });
