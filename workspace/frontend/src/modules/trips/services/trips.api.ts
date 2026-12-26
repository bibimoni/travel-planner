import type { Paginated } from '@/shared/types/api';
import type { UserBrief, GroupRole, TripStatus } from '@/shared/types/domain';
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
import { daysFromToday } from '@/shared/lib/format';
import { isGinTripId } from '@/modules/trips/tripId';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { ginStatuses } from '@/modules/declarations/services/declarations.gin';

import { ginInvitesApi } from './invites.gin';

export type TripListFilter = {
  q?: string;
  /** 'active' is every trip that has not ended. */
  status?: 'active' | TripStatus;
};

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
  revision?: string;
  archived?: boolean;
  startDate?: string;
  scheduleId?: string;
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
  hasUnread: false,
  keptPlanCount: 0,
  confirmedCount: 0,
  myDeclaration: 'none',
  revision: trip.revision,
  myRole: trip.role ?? 'leader',
  endDate: trip.endDate ?? null,
  lastActivityAt: trip.createdAt,
  coverUrl: trip.coverUrl ?? null,
  archived: trip.archived ?? false,
  startDate: trip.startDate ?? null,
  scheduleId: trip.scheduleId ?? null,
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
  quickCreate: async (idea: string) =>
    toTrip(await api.post<WireTrip>(ENDPOINTS.TRIPS.QUICK, { idea })),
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
  /** An empty cover removes it; two empty dates clear the days. */
  update: async (
    tripId: string,
    input: TripInfoInput & { revision?: string }
  ) => {
    if (!isGinTripId(tripId))
      return api.patch<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId), input);
    const { name, endDate, coverUrl, revision, startDate, description } = input;
    return toTrip(
      await api.patch<WireTrip>(ENDPOINTS.TRIPS.DETAIL(tripId), {
        name,
        endDate,
        revision,
        startDate,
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
    const items = all.filter(trip => {
      const state = trip.archived ? 'ended' : trip.status;
      if (!filter.status) return true;
      return filter.status === 'active'
        ? state !== 'ended'
        : state === filter.status;
    });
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

  /** Trips I left: Gin gives only their id and name, to invite from (UC-04-0001 2.2). */
  left: async (): Promise<{ id: string; name: string }[]> =>
    (
      await api.query<(WireTrip & { left?: boolean })[]>(ENDPOINTS.TRIPS.LIST, {
        includeLeft: true,
      })
    ).filter(row => row.left),

  /** A Phó nhóm passes their role to an ordinary member (UC-03-0005 1.2). */
  handOverDeputy: (tripId: string, userId: string) =>
    api.post(`/trips/${tripId}/deputy`, { userId }),
  removeMember: (tripId: string, userId: string) =>
    api.delete(ENDPOINTS.TRIPS.MEMBER(tripId, userId)),
  changeRole: (tripId: string, userId: string, role: GroupRole) => {
    if (!isGinTripId(tripId))
      return api.patch<TripMember>(ENDPOINTS.TRIPS.MEMBER(tripId, userId), {
        role,
      });
    // Gin hands the leader role over on its own route.
    return role === 'leader'
      ? api.post(`/trips/${tripId}/leader`, { userId })
      : api.post(`/trips/${tripId}/members/${userId}/role`, { role });
  },
  members: async (tripId: string): Promise<TripMember[]> => {
    if (!isGinTripId(tripId))
      return api.get<TripMember[]>(ENDPOINTS.TRIPS.MEMBERS(tripId));
    // Gin keeps the declaration status with the requirements, not the members.
    const [trip, statuses] = await Promise.all([
      api.get<WireTrip>(ENDPOINTS.TRIPS.DETAIL(tripId)),
      ginStatuses(tripId),
    ]);
    const byUser = new Map(statuses.members.map(m => [m.userId, m.status]));
    return (trip.members ?? []).map(row => ({
      ...toMember(row),
      declaration: byUser.get(row.userId) ?? 'none',
    }));
  },

  inviteLink: (tripId: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.link(tripId)
      : api.get<null | InviteLink>(ENDPOINTS.TRIPS.INVITE_LINK(tripId)),
  createInviteLink: (tripId: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.createLink(tripId)
      : api.post<InviteLink>(ENDPOINTS.TRIPS.INVITE_LINK(tripId)),
  invitations: (tripId: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.invitations(tripId)
      : api.get<PendingInvitation[]>(ENDPOINTS.TRIPS.INVITATIONS(tripId)),
  contacts: (q: string, tripId?: string) =>
    tripId && isGinTripId(tripId)
      ? ginInvitesApi.friends(tripId)
      : api.get<Contact[]>(ENDPOINTS.USERS.CONTACTS, { params: { q } }),
  revokeInvitation: (tripId: string, invitationId: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.revoke(invitationId)
      : api.delete(ENDPOINTS.TRIPS.INVITATION(tripId, invitationId)),
  previousTripPeople: async (tripId: string, fromTripId: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.previousTripPeople(tripId, fromTripId)
      : (await tripsApi.members(fromTripId)).map(m => m.user),
  moveInviteLink: (tripId: string, expiresAt: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.moveLink(tripId, expiresAt)
      : api.post<InviteLink>(ENDPOINTS.TRIPS.INVITE_LINK(tripId), {
          expiresInDays: daysFromToday(expiresAt),
        }),
  invite: (tripId: string, userIds: string[], expiresAt?: string) =>
    isGinTripId(tripId)
      ? ginInvitesApi.invite(tripId, userIds, expiresAt)
      : api.post<InviteResult>(ENDPOINTS.TRIPS.INVITATIONS(tripId), {
          userIds,
          expiresAt,
        }),

  ledgerSummary: (tripId: string) =>
    api.get<LedgerSummary>(ENDPOINTS.TRIPS.LEDGER_SUMMARY(tripId)),
};
