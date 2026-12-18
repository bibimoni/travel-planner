import type { Paginated } from '@/shared/types/api';
import type { UserBrief, GroupRole } from '@/shared/types/domain';
import type {
  Trip,
  Contact,
  InviteLink,
  TripMember,
  TripSummary,
  InviteResult,
  LedgerSummary,
  TripInfoInput,
  CreateTripInput,
  PendingInvitation,
} from '@/modules/trips/types';

import { api } from '@/shared/lib/api';
import { isGinTripId } from '@/modules/trips/tripId';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { ginStatuses } from '@/modules/declarations/services/declarations.gin';

export type TripListFilter = { q?: string; status?: 'ended' | 'active' };

/** Gin's trip: only name, description and status exist so far (first slice). */
type WireTrip = {
  id: string;
  name: string;
  status: string;
  role?: GroupRole;
  endDate?: string;
  /** Sent by the list only. */
  createdAt: string;
  coverUrl?: string;
  archived?: boolean;
  startDate?: string;
  description?: string;
  members?: {
    userId: string;
    role: GroupRole;
    joinedAt: string;
    avatarUrl?: string;
    displayName: string;
  }[];
};

const toMember = (
  row: NonNullable<WireTrip['members']>[number]
): TripMember => ({
  role: row.role,
  declaration: 'none',
  joinedAt: row.joinedAt,
  user: {
    id: row.userId,
    avatarUrl: row.avatarUrl,
    username: row.displayName,
    fullName: row.displayName,
  },
});

const toTrip = (trip: WireTrip, me?: UserBrief): Trip => ({
  id: trip.id,
  location: '',
  name: trip.name,
  archived: false,
  hasUnread: false,
  keptPlanCount: 0,
  confirmedCount: 0,
  myDeclaration: 'none',
  myRole: trip.role ?? 'leader',
  endDate: trip.endDate ?? null,
  lastActivityAt: trip.createdAt,
  coverUrl: trip.coverUrl ?? null,
  startDate: trip.startDate ?? null,
  description: trip.description ?? '',
  members: trip.members?.map(row => toMember(row).user) ?? (me ? [me] : []),
  status: (trip.status === 'in_progress'
    ? 'ongoing'
    : trip.status) as Trip['status'],
});

const withDeclarations = async (tripId: string, trip: Trip): Promise<Trip> => {
  const statuses = await ginStatuses(tripId);
  return {
    ...trip,
    myDeclaration: statuses.myStatus,
    confirmedCount: statuses.confirmedCount,
  };
};

/** UUIDs come from Gin; other ids are demo trips that only exist in the mocks. */
const getTrip = async (tripId: string): Promise<Trip> =>
  isGinTripId(tripId)
    ? withDeclarations(
        tripId,
        toTrip(await api.get<WireTrip>(ENDPOINTS.TRIPS.DETAIL(tripId)))
      )
    : api.get<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId));

export const tripsApi = {
  get: (tripId: string) => getTrip(tripId),
  leave: (tripId: string) => api.post<null>(ENDPOINTS.TRIPS.LEAVE(tripId)),
  archive: (tripId: string) => api.post<Trip>(ENDPOINTS.TRIPS.ARCHIVE(tripId)),
  quickCreate: (idea: string) =>
    api.post<Trip>(ENDPOINTS.TRIPS.QUICK, { idea }),
  /** Gin stores the name, description, dates and invitees; invitees and cover URL. */
  create: async (input: CreateTripInput) => {
    const { name, endDate, coverUrl, startDate, inviteeIds, description } =
      input;
    return toTrip(
      await api.post<WireTrip>(ENDPOINTS.TRIPS.LIST, {
        name,
        coverUrl,
        inviteeIds,
        description,
        endDate: endDate || null,
        startDate: startDate || null,
      })
    );
  },
  /** Gin edits name, description and cover only; an empty cover removes it. */
  update: async (tripId: string, input: TripInfoInput) => {
    if (!isGinTripId(tripId))
      return api.patch<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId), input);
    const { name, coverUrl, description } = input;
    return toTrip(
      await api.patch<WireTrip>(ENDPOINTS.TRIPS.DETAIL(tripId), {
        name,
        description,
        coverUrl: coverUrl ?? '',
      })
    );
  },
  /** Gin lists the caller's trips unpaged; each row is filled from the trip's own detail. */
  list: async (
    filter: TripListFilter = {}
  ): Promise<Paginated<TripSummary>> => {
    const rows = await api.query<WireTrip[]>(ENDPOINTS.TRIPS.LIST, {
      q: filter.q ?? '',
    });
    const all = await Promise.all(
      rows.map(async row => ({
        ...(await getTrip(row.id)),
        myRole: row.role ?? 'member',
        archived: row.archived ?? false,
      }))
    );
    const items = all.filter(
      trip =>
        !filter.status ||
        (filter.status === 'ended') ===
          (trip.status === 'ended' || trip.archived)
    );
    return {
      items,
      meta: {
        page: 1,
        totalPage: 1,
        total: items.length,
        pageSize: items.length,
      },
    };
  },

  removeMember: (tripId: string, userId: string) =>
    api.delete(ENDPOINTS.TRIPS.MEMBER(tripId, userId)),
  changeRole: (tripId: string, userId: string, role: GroupRole) =>
    api.patch<TripMember>(ENDPOINTS.TRIPS.MEMBER(tripId, userId), { role }),
  members: async (tripId: string) =>
    isGinTripId(tripId)
      ? ((await api.get<WireTrip>(ENDPOINTS.TRIPS.DETAIL(tripId))).members?.map(
          toMember
        ) ?? [])
      : api.get<TripMember[]>(ENDPOINTS.TRIPS.MEMBERS(tripId)),

  contacts: (q: string) =>
    api.get<Contact[]>(ENDPOINTS.USERS.CONTACTS, { params: { q } }),
  inviteLink: (tripId: string) =>
    api.get<null | InviteLink>(ENDPOINTS.TRIPS.INVITE_LINK(tripId)),
  createInviteLink: (tripId: string) =>
    api.post<InviteLink>(ENDPOINTS.TRIPS.INVITE_LINK(tripId)),
  invitations: (tripId: string) =>
    api.get<PendingInvitation[]>(ENDPOINTS.TRIPS.INVITATIONS(tripId)),
  revokeInvitation: (tripId: string, invitationId: string) =>
    api.delete(ENDPOINTS.TRIPS.INVITATION(tripId, invitationId)),
  invite: (tripId: string, userIds: string[]) =>
    api.post<InviteResult>(ENDPOINTS.TRIPS.INVITATIONS(tripId), {
      userIds,
    }),

  ledgerSummary: (tripId: string) =>
    api.get<LedgerSummary>(ENDPOINTS.TRIPS.LEDGER_SUMMARY(tripId)),
};
