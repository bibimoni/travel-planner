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
import { suggestBlocker } from '@/modules/trips/components/tripStatus';

import { tripsApi, type TripListFilter } from './trips.api';

/** How often to look for new khai báo while some are missing. */
const DECLARATION_POLL_MS = 30_000;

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

export const useLeftTrips = () =>
  useQuery({ queryFn: tripsApi.left, queryKey: ['trips', 'left'] });

export const useTrip = (tripId: string) =>
  useQuery({
    enabled: !!tripId,
    queryKey: tripKeys.detail(tripId),
    queryFn: () => tripsApi.get(tripId),
    // Others confirm on their own devices; "Gợi ý phương án" opens once all have.
    refetchInterval: ({ state: { data } }) =>
      data?.status === 'planning' && !data.archived && suggestBlocker(data)
        ? DECLARATION_POLL_MS
        : false,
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
    // A refused edit reloads too, so the form shows what someone else saved.
    onSettled: invalidate,
    mutationFn: (input: TripInfoInput & { revision?: string }) =>
      tripsApi.update(tripId, input),
  });
};

export const useRemoveMember = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSettled: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: (userId: string) => tripsApi.removeMember(tripId, userId),
  });
};

export const useChangeRole = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSettled: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: ({ role, userId }: { userId: string; role: GroupRole }) =>
      tripsApi.changeRole(tripId, userId, role),
  });
};

export const useHandOverDeputy = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    onSettled: invalidate,
    meta: { skipErrorToast: true },
    mutationFn: (userId: string) => tripsApi.handOverDeputy(tripId, userId),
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
      router.replace(ROUTES.TRIPS.LIST);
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
    mutationFn: ({
      userIds,
      expiresAt,
    }: {
      userIds: string[];
      expiresAt?: string;
    }) => tripsApi.invite(tripId, userIds, expiresAt),
  });
};

export const useRevokeInvitation = (tripId: string) => {
  const invalidate = useInvalidateTrips();
  return useMutation({
    // An invitation answered a moment ago also has to leave the list.
    onSettled: invalidate,
    mutationFn: (invitationId: string) =>
      tripsApi.revokeInvitation(tripId, invitationId),
  });
};

export const useInviteLink = (tripId: string, enabled = true) =>
  useQuery({
    enabled,
    // A stale "no link" would replace a link someone else has just made.
    refetchOnMount: 'always',
    queryFn: () => tripsApi.inviteLink(tripId),
    queryKey: ['trips', tripId, 'invite-link'] as const,
  });

/** A new link; the old one stops working (UC-04-0002 1.1, 2.2). */
export const useCreateInviteLink = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => tripsApi.createInviteLink(tripId),
    onSuccess: link => qc.setQueryData(['trips', tripId, 'invite-link'], link),
  });
};

/** Changes when the link stops working; the link stays (UC-04-0002 1.2). */
export const useMoveInviteLink = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    meta: { skipErrorToast: true },
    onSuccess: link => qc.setQueryData(['trips', tripId, 'invite-link'], link),
    mutationFn: (expiresAt: string) =>
      tripsApi.moveInviteLink(tripId, expiresAt),
  });
};

export const usePreviousTripPeople = (tripId: string, fromTripId: string) =>
  useQuery({
    enabled: !!fromTripId,
    queryFn: () => tripsApi.previousTripPeople(tripId, fromTripId),
    queryKey: ['trips', tripId, 'previous-people', fromTripId] as const,
  });
