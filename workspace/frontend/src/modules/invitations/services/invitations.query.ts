import type { Trip } from '@/modules/trips/types';
import type {
  Invitation,
  InviteLinkPreview,
} from '@/modules/invitations/types';

import { useRouter } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const invitationsApi = {
  mine: () => api.get<Invitation[]>(ENDPOINTS.INVITATIONS.MINE),
  accept: (id: string) => api.post<Trip>(ENDPOINTS.INVITATIONS.ACCEPT(id)),
  decline: (id: string) => api.post<null>(ENDPOINTS.INVITATIONS.DECLINE(id)),
  joinLink: (code: string) =>
    api.post<Trip>(ENDPOINTS.INVITATIONS.JOIN_LINK(code)),
  preview: (code: string) =>
    api.get<InviteLinkPreview>(ENDPOINTS.INVITATIONS.LINK(code), {
      skipAuthRedirect: true,
    }),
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
  return (trip: Trip) => {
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
