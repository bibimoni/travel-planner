import type { UserBrief } from '@/shared/types/domain';
import type {
  Contact,
  InviteLink,
  InviteResult,
  PendingInvitation,
} from '@/modules/trips/types';

import { api } from '@/shared/lib/api';

export type WirePerson = {
  userId: string;
  avatarUrl?: string;
  displayName: string;
};

export type WireInvitation = {
  id: string;
  token?: string;
  tripId: string;
  tripName: string;
  createdAt: string;
  expiresAt: string;
  inviter: WirePerson;
  type: 'qr' | 'link' | 'direct';
  recipients?: (WirePerson & { status: string })[];
};

export const toUser = (person: WirePerson): UserBrief => ({
  id: person.userId,
  avatarUrl: person.avatarUrl,
  fullName: person.displayName,
  username: person.displayName,
});

const base = (tripId: string) => `/trips/${tripId}`;

const list = (tripId: string) =>
  api.get<WireInvitation[]>(`${base(tripId)}/invitations`);

const toLink = (row: WireInvitation): InviteLink => ({
  code: row.token!,
  expiresAt: row.expiresAt,
  url: `${window.location.origin}/invite/${row.token}`,
});

export const ginInvitesApi = {
  revoke: (invitationId: string) =>
    api.post(`/invitations/${invitationId}/revoke`),
  /** A new link; the old one and its QR code stop working. */
  createLink: async (tripId: string) =>
    toLink(await api.post<WireInvitation>(`${base(tripId)}/invite-link`)),
  /** Same link and QR code, new expiry. */
  moveLink: async (tripId: string, expiresAt: string) =>
    toLink(
      await api.patch<WireInvitation>(`${base(tripId)}/invite-link`, {
        expiresAt,
      })
    ),
  link: async (tripId: string): Promise<null | InviteLink> => {
    const row = (await list(tripId)).find(r => r.type !== 'direct' && r.token);
    return row ? toLink(row) : null;
  },
  /** Who was on an earlier trip, friends or not. */
  previousTripPeople: async (
    tripId: string,
    fromTripId: string
  ): Promise<UserBrief[]> => {
    const out = await api.query<{ candidates: WirePerson[] }>(
      `${base(tripId)}/invite-candidates`,
      { tripId: fromTripId, source: 'previous_trip' }
    );
    return out.candidates.map(toUser);
  },
  friends: async (tripId: string): Promise<Contact[]> => {
    const out = await api.query<{
      candidates: (WirePerson & { status: string })[];
    }>(`${base(tripId)}/invite-candidates`, { source: 'friends' });
    return out.candidates.map(c => ({
      ...toUser(c),
      email: '',
      pendingInvite: c.status === 'pending',
    }));
  },
  invite: async (
    tripId: string,
    userIds: string[],
    expiresAt?: string
  ): Promise<InviteResult> => {
    const out = await api.post<{
      invited: string[];
      skipped: (WirePerson & { reason: 'member' | 'pending' })[];
    }>(`${base(tripId)}/invitations`, { userIds, expiresAt });
    return {
      invited: out.invited ?? [],
      skipped: out.skipped.map(s => ({
        reason: s.reason,
        userId: s.userId,
        name: s.displayName,
      })),
    };
  },
  /** One row per invitation still waiting. */
  invitations: async (tripId: string): Promise<PendingInvitation[]> =>
    (await list(tripId)).flatMap<PendingInvitation>(row => {
      if (row.type !== 'direct')
        return [
          {
            id: row.id,
            kind: 'link',
            label: 'Liên kết mời',
            expiresAt: row.expiresAt,
          },
        ];
      const waiting = (row.recipients ?? []).filter(
        r => r.status === 'pending'
      );
      if (!waiting.length) return [];
      return [
        {
          id: row.id,
          kind: 'user',
          expiresAt: row.expiresAt,
          userIds: waiting.map(r => r.userId),
          label: waiting.map(r => r.displayName).join(', '),
        },
      ];
    }),
};
