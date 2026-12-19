import type { GroupRole } from '@/shared/types/domain';
import type { TripInfoInput, CreateTripInput } from '@/modules/trips/types';

import { useRouter } from 'next/navigation';
import {
  useQuery,
  useMutation,
  useQueryClient,
  keepPreviousData,
} from '@tanstack/react-query';

import { ROUTES } from '@/shared/constants/routes';

import { tripsApi, type TripListFilter } from './trips.api';

export const tripKeys = {
  all: ['trips'] as const,
  detail: (id: string) => ['trips', id] as const,
  contacts: (q: string) => ['contacts', q] as const,
  list: (f: TripListFilter) => ['trips', 'list', f] as const,
  members: (id: string) => ['trips', id, 'members'] as const,
  ledger: (id: string) => ['trips', id, 'ledger-summary'] as const,
  invitations: (id: string) => ['trips', id, 'invitations'] as const,
};

export const useTrips = (filter: TripListFilter = {}) =>
  useQuery({
    queryKey: tripKeys.list(filter),
    placeholderData: keepPreviousData,
    queryFn: () => tripsApi.list(filter),
  });

export const useTrip = (tripId: string) =>
  useQuery({
    queryKey: tripKeys.detail(tripId),
    queryFn: () => tripsApi.get(tripId),
  });

export const useTripMembers = (tripId: string, enabled = true) =>
  useQuery({
    enabled,
    queryKey: tripKeys.members(tripId),
    queryFn: () => tripsApi.members(tripId),
  });

export const useLedgerSummary = (tripId: string) =>
  useQuery({
    queryKey: tripKeys.ledger(tripId),
    queryFn: () => tripsApi.ledgerSummary(tripId),
  });

export const useTripInvitations = (tripId: string) =>
  useQuery({
    queryKey: tripKeys.invitations(tripId),
    queryFn: () => tripsApi.invitations(tripId),
  });

export const useContacts = (q: string, tripId?: string) =>
  useQuery({
    placeholderData: keepPreviousData,
    queryFn: () => tripsApi.contacts(q, tripId),
    queryKey: [...tripKeys.contacts(q), tripId ?? null],
  });

/** Everything trip-related is cheap to refetch; invalidate broadly. */
const useInvalidateTrips = () => {
  const qc = useQueryClient();
  return () => {
    qc.invalidateQueries({ queryKey: tripKeys.all });
    qc.invalidateQueries({ queryKey: ['home'] });
  };
};

export const useCreateTrip = () => {
  const router = useRouter();
  const invalidate = useInvalidateTrips();
  return useMutation({
    mutationFn: (input: CreateTripInput) => tripsApi.create(input),
    onSuccess: trip => {
      invalidate();
      router.push(ROUTES.TRIPS.DETAIL(trip.id));
    },
  });
};

export const useQuickCreateTrip = () => {
  const router = useRouter();
  const invalidate = useInvalidateTrips();
  return useMutation({
    mutationFn: tripsApi.quickCreate,
    onSuccess: trip => {
      invalidate();
      router.push(ROUTES.TRIPS.DETAIL(trip.id));
    },
  });
};

export const useUpdateTrip = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSuccess: invalidate,
    mutationFn: (input: TripInfoInput) => tripsApi.update(tripId, input),
  });
};

export const useRemoveMember = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSuccess: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: (userId: string) => tripsApi.removeMember(tripId, userId),
  });
};

export const useChangeRole = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSuccess: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: ({ role, userId }: { userId: string; role: GroupRole }) =>
      tripsApi.changeRole(tripId, userId, role),
  });
};

export const useLeaveTrip = (tripId: string) => {
  const router = useRouter();
  const invalidate = useInvalidateTrips();
  return useMutation({
    meta: { skipErrorToast: true },
    mutationFn: () => tripsApi.leave(tripId),
    onSuccess: () => {
      invalidate();
      router.replace(ROUTES.DASHBOARD);
    },
  });
};

export const useArchiveTrip = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSuccess: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: () => tripsApi.archive(tripId),
  });
};

export const useInvite = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSuccess: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: (userIds: string[]) => tripsApi.invite(tripId, userIds),
  });
};

export const useRevokeInvitation = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSuccess: invalidate,
    mutationFn: (invitationId: string) =>
      tripsApi.revokeInvitation(tripId, invitationId),
  });
};

export const useInviteLink = (tripId: string, enabled = true) =>
  useQuery({
    enabled,
    queryFn: () => tripsApi.inviteLink(tripId),
    queryKey: ['trips', tripId, 'invite-link'] as const,
  });

/** Sets how long the link works; the link itself stays (UC-04-0002). */
export const useCreateInviteLink = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    onSuccess: link => qc.setQueryData(['trips', tripId, 'invite-link'], link),
    mutationFn: (expiresInDays?: number) =>
      tripsApi.createInviteLink(tripId, expiresInDays),
  });
};
