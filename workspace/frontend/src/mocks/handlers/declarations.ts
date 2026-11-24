import type { DeclarationDraftInput } from '@/modules/declarations/types';
import type {
  Declaration,
  MemberDeclaration,
} from '@/modules/declarations/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, session, unauthorized } from '../http';

const SHARE_LABELS: Record<keyof Declaration['shared'], string> = {
  walking: 'đi bộ mỗi ngày',
  places: 'địa điểm đã chọn',
  freeDates: 'thời gian rảnh',
  constraints: 'giới hạn khác',
  budgetPerDay: 'ngân sách tối đa',
};

const emptyDeclaration = (): Declaration => ({
  note: '',
  places: [],
  walking: null,
  freeDates: [],
  status: 'none',
  constraints: [],
  budgetPerDay: null,
  shared: {
    places: false,
    walking: false,
    freeDates: true,
    constraints: false,
    budgetPerDay: false,
  },
});

const mySummary = (d: Declaration) => {
  const keys = Object.keys(d.shared) as (keyof Declaration['shared'])[];
  const shared = keys.filter(k => d.shared[k]).map(k => SHARE_LABELS[k]);
  const hidden = keys.filter(k => !d.shared[k]).map(k => SHARE_LABELS[k]);
  return {
    sharedSummary: shared.length ? shared.join(', ') : null,
    privateSummary: hidden.length
      ? `${hidden.join(', ').replace(/^./, c => c.toUpperCase())} giữ riêng`
      : null,
  };
};

const tripDates = (tripId: string) => {
  const trip = db.trips.find(t => t.id === tripId);
  if (!trip?.startDate) return [];
  const out: string[] = [];
  const end = new Date(trip.endDate ?? trip.startDate);
  for (let d = new Date(trip.startDate); d <= end; d.setDate(d.getDate() + 1)) {
    out.push(d.toISOString().slice(0, 10));
  }
  return out;
};

const syncTrip = (
  tripId: string,
  userId: string,
  status: Declaration['status']
) => {
  const trip = db.trips.find(t => t.id === tripId);
  const member = db.members[tripId]?.find(m => m.user.id === userId);
  if (member) member.declaration = status;
  if (trip) {
    trip.myDeclaration = status;
    trip.confirmedCount =
      db.members[tripId]?.filter(m => m.declaration === 'confirmed').length ??
      0;
  }
};

export const declarationHandlers = [
  http.get(
    api(ENDPOINTS.TRIPS.MY_DECLARATION(':tripId')),
    async ({ params }) => {
      if (!session.userId()) return unauthorized();
      return ok(
        db.myDeclarations[params.tripId as string] ?? emptyDeclaration()
      );
    }
  ),

  http.put(
    api(ENDPOINTS.TRIPS.MY_DECLARATION(':tripId')),
    async ({ params, request }) => {
      const userId = session.userId();
      if (!userId) return unauthorized();
      const tripId = params.tripId as string;
      const input = await body<DeclarationDraftInput>(request);
      const current = db.myDeclarations[tripId] ?? emptyDeclaration();
      db.myDeclarations[tripId] = {
        ...current,
        ...input,
        status: 'draft',
        confirmedAt: null,
      };
      syncTrip(tripId, userId, 'draft');
      persist();
      return ok(db.myDeclarations[tripId]);
    }
  ),

  http.post(
    api(ENDPOINTS.TRIPS.CONFIRM_DECLARATION(':tripId')),
    async ({ params, request }) => {
      const userId = session.userId();
      if (!userId) return unauthorized();
      const tripId = params.tripId as string;
      const input = await body<Partial<DeclarationDraftInput>>(request);
      const current = db.myDeclarations[tripId] ?? emptyDeclaration();
      db.myDeclarations[tripId] = {
        ...current,
        ...input,
        status: 'confirmed',
        confirmedAt: new Date().toISOString(),
      };
      syncTrip(tripId, userId, 'confirmed');
      persist();
      return ok(db.myDeclarations[tripId]);
    }
  ),

  http.get(api(ENDPOINTS.TRIPS.DECLARATIONS(':tripId')), async ({ params }) => {
    const userId = session.userId();
    const user = findUser(userId);
    if (!user) return unauthorized();
    const tripId = params.tripId as string;
    const mine = db.myDeclarations[tripId] ?? emptyDeclaration();
    const me: MemberDeclaration = {
      isMe: true,
      status: mine.status,
      user: toBrief(user),
      ...(mine.status === 'none'
        ? { sharedSummary: null, privateSummary: null }
        : mySummary(mine)),
    };
    const others =
      db.otherDeclarations[tripId] ??
      (db.members[tripId] ?? [])
        .filter(m => m.user.id !== userId)
        .map(m => ({
          isMe: false,
          user: m.user,
          sharedSummary: null,
          privateSummary: null,
          status: m.declaration,
        }));
    // Keep the order of the member list: leader first, then "Bạn".
    const [first, ...rest] = others;
    return ok({
      tripDates: tripDates(tripId),
      members: first ? [first, me, ...rest] : [me],
    });
  }),

  http.post(
    api(ENDPOINTS.TRIPS.REMIND_DECLARATION(':tripId', ':userId')),
    async ({ params }) => {
      db.messages[params.tripId as string]?.push({
        id: id('m'),
        kind: 'event',
        sentAt: new Date().toISOString(),
        text: `Đã nhắc ${findUser(params.userId as string)?.fullName ?? 'thành viên'} khai báo`,
      });
      persist();
      return ok(null);
    }
  ),
];
