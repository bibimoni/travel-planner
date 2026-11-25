import type { GroupRole } from '@/shared/types/domain';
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

export const tripsApi = {
  get: (tripId: string) => api.get<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId)),
  leave: (tripId: string) => api.post<null>(ENDPOINTS.TRIPS.LEAVE(tripId)),
  archive: (tripId: string) => api.post<Trip>(ENDPOINTS.TRIPS.ARCHIVE(tripId)),
  quickCreate: (idea: string) =>
    api.post<Trip>(ENDPOINTS.TRIPS.QUICK, { idea }),
  create: (input: CreateTripInput) =>
    api.post<Trip>(ENDPOINTS.TRIPS.LIST, input),
  list: (params: TripListFilter = {}) =>
    api.getPage<TripSummary>(ENDPOINTS.TRIPS.LIST, { params }),
  update: (tripId: string, input: TripInfoInput) =>
    api.patch<Trip>(ENDPOINTS.TRIPS.DETAIL(tripId), input),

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
