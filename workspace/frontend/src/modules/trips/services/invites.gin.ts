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
  createLink: async (tripId: string, expiresInDays?: number) =>
    toLink(
      await api.post<WireInvitation>(`${base(tripId)}/invite-link`, {
        expiresInDays,
      })
    ),
  link: async (tripId: string): Promise<null | InviteLink> => {
    const row = (await list(tripId)).find(r => r.type !== 'direct' && r.token);
    return row ? toLink(row) : null;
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
  invite: async (tripId: string, userIds: string[]): Promise<InviteResult> => {
    const out = await api.post<{
      invited: string[];
      skipped: (WirePerson & { reason: 'member' | 'pending' })[];
    }>(`${base(tripId)}/invitations`, { userIds });
    return {
      invited: out.invited ?? [],
      skipped: out.skipped.map(s => ({
        reason: s.reason,
        userId: s.userId,
        name: s.displayName,
      })),
    };
  },
  /** One row per invitation still waiting; revoking works on the whole row. */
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
