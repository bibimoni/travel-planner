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
import { ENDPOINTS } from '@/shared/constants/endpoints';

export type TripListFilter = { q?: string; status?: 'ended' | 'active' };

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Gin's trip: only name, description and status exist so far (first slice). */
type WireTrip = {
  id: string;
  name: string;
  status: string;
  endDate?: string;
  createdAt: string;
  startDate?: string;
  description?: string;
  coverUrl?: string;
};

const toTrip = (trip: WireTrip, me?: UserBrief): Trip => ({
  id: trip.id,
  location: '',
  coverUrl: trip.coverUrl ?? null,
  name: trip.name,
  archived: false,
  myRole: 'leader',
  hasUnread: false,
  keptPlanCount: 0,
  confirmedCount: 0,
  myDeclaration: 'none',
  members: me ? [me] : [],
  endDate: trip.endDate ?? null,
  lastActivityAt: trip.createdAt,
  startDate: trip.startDate ?? null,
  description: trip.description ?? '',
  status: (trip.status === 'in_progress'
    ? 'ongoing'
    : trip.status) as Trip['status'],
});

export const tripsApi = {
  leave: (tripId: string) => api.post<null>(ENDPOINTS.TRIPS.LEAVE(tripId)),
  archive: (tripId: string) => api.post<Trip>(ENDPOINTS.TRIPS.ARCHIVE(tripId)),
  quickCreate: (idea: string) =>
    api.post<Trip>(ENDPOINTS.TRIPS.QUICK, { idea }),
  list: (params: TripListFilter = {}) =>
    api.getPage<TripSummary>(ENDPOINTS.TRIPS.LIST, { params }),
  update: (tripId: string, input: TripInfoInput) =>
    api.patch<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId), input),
  /** UUIDs come from Gin; other ids are demo trips that only exist in the mocks. */
  get: async (tripId: string) =>
    UUID.test(tripId)
      ? toTrip(await api.get<WireTrip>(ENDPOINTS.TRIPS.DETAIL(tripId)))
      : api.get<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId)),
  /** Gin stores the name, description, dates and invitees; invitees and cover URL. */
  create: async (input: CreateTripInput) => {
    const { name, endDate, startDate, inviteeIds, description, coverUrl } =
      input;
    return toTrip(
      await api.post<WireTrip>(ENDPOINTS.TRIPS.LIST, {
        name,
        inviteeIds,
        description,
        coverUrl,
        endDate: endDate || null,
        startDate: startDate || null,
      })
    );
  },

  members: (tripId: string) =>
    api.get<TripMember[]>(ENDPOINTS.TRIPS.MEMBERS(tripId)),
  removeMember: (tripId: string, userId: string) =>
    api.delete(ENDPOINTS.TRIPS.MEMBER(tripId, userId)),
  changeRole: (tripId: string, userId: string, role: GroupRole) =>
    api.patch<TripMember>(ENDPOINTS.TRIPS.MEMBER(tripId, userId), { role }),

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
