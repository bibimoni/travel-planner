import type {
  Invitation,
  InviteLinkPreview,
} from '@/modules/invitations/types';

import { useRouter } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import {
  toUser,
  type WireInvitation,
} from '@/modules/trips/services/invites.gin';

const toInvitation = (row: WireInvitation): Invitation => ({
  id: row.id,
  joinedMembers: [],
  createdAt: row.createdAt,
  inviter: toUser(row.inviter),
  trip: {
    location: '',
    endDate: null,
    id: row.tripId,
    coverUrl: null,
    startDate: null,
    name: row.tripName,
  },
});

const byToken = (code: string) => `/invitations/by-token/${code}`;

export const invitationsApi = {
  decline: (id: string) => api.post<null>(`/invitations/${id}/decline`),
  declineLink: (code: string) => api.post<null>(`${byToken(code)}/decline`),
  accept: (id: string) => api.post<{ id: string }>(`/invitations/${id}/accept`),
  joinLink: (code: string) =>
    api.post<{ id: string }>(`${byToken(code)}/accept`),
  mine: async () =>
    (await api.get<WireInvitation[]>('/me/invitations')).map(toInvitation),
  preview: async (code: string): Promise<InviteLinkPreview> => {
    const row = await api.get<WireInvitation & { alreadyMember: boolean }>(
      byToken(code),
      { skipAuthRedirect: true }
    );
    const { trip, inviter, joinedMembers } = toInvitation(row);
    const { alreadyMember } = row;
    return {
      code,
      trip,
      inviter,
      joinedMembers,
      alreadyMember,
      expired: false,
    };
  },
};

export const invitationKeys = {
  mine: ['invitations'] as const,
  link: (code: string) => ['invite-link', code] as const,
};

export const useMyInvitations = (enabled = true) =>
  useQuery({
    enabled,
    queryFn: invitationsApi.mine,
    queryKey: invitationKeys.mine,
  });

export const useInviteLinkPreview = (code: string) =>
  useQuery({
    retry: false,
    queryKey: invitationKeys.link(code),
    queryFn: () => invitationsApi.preview(code),
  });

const useAfterJoin = () => {
  const qc = useQueryClient();
  const router = useRouter();
  return (trip: { id: string }) => {
    qc.invalidateQueries({ queryKey: invitationKeys.mine });
    qc.invalidateQueries({ queryKey: ['trips'] });
    qc.invalidateQueries({ queryKey: ['home'] });
    router.push(ROUTES.TRIPS.DETAIL(trip.id));
  };
};

export const useAcceptInvitation = () =>
  useMutation({ onSuccess: useAfterJoin(), mutationFn: invitationsApi.accept });

export const useJoinByLink = () =>
  useMutation({
    onSuccess: useAfterJoin(),
    mutationFn: invitationsApi.joinLink,
  });

export const useDeclineByLink = () =>
  useMutation({ mutationFn: invitationsApi.declineLink });

export const useDeclineInvitation = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: invitationsApi.decline,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: invitationKeys.mine });
      qc.invalidateQueries({ queryKey: ['home'] });
    },
  });
};
