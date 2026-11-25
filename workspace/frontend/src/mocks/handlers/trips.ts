import type { HomeFeed } from '@/modules/home/types';
import type { GroupRole } from '@/shared/types/domain';
import type {
  Trip,
  TripInfoInput,
  CreateTripInput,
  QuickCreateTripInput,
} from '@/modules/trips/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { id, ok, api, body, fail, session, unauthorized } from '../http';
import {
  db,
  persist,
  toBrief,
  findUser,
  HOME_EXTRAS,
  COVER_CHOICES,
  REFERENCE_TRIPS,
} from '../db';

const me = () => findUser(session.userId());

const myTrips = (userId: string) =>
  db.trips.filter(t => db.membership[userId]?.includes(t.id));

const tripFor = (userId: string, tripId: string) =>
  myTrips(userId).find(t => t.id === tripId);

const notFound = () =>
  fail(
    404,
    'Không tìm thấy chuyến đi hoặc bạn không còn trong chuyến đi này.',
    'TRIP_NOT_FOUND'
  );

const createTrip = (
  userId: string,
  input: Partial<Trip> & { name: string }
): Trip => {
  const user = findUser(userId)!;
  const trip: Trip = {
    id: id('t'),
    endDate: null,
    startDate: null,
    description: '',
    myRole: 'leader',
    keptPlanCount: 0,
    hasUnread: false,
    confirmedCount: 0,
    lastMessage: null,
    status: 'planning',
    location: 'Hà Nội',
    myDeclaration: 'none',
    sourceGroupName: null,
    members: [toBrief(user)],
    lastActivityAt: new Date().toISOString(),
    coverUrl: COVER_CHOICES[db.trips.length % COVER_CHOICES.length]!,
    ...input,
  };
  db.trips.unshift(trip);
  db.membership[userId] = [trip.id, ...(db.membership[userId] ?? [])];
  db.members[trip.id] = [
    {
      role: 'leader',
      user: toBrief(user),
      declaration: 'none',
      joinedAt: trip.lastActivityAt,
    },
  ];
  db.messages[trip.id] = [
    {
      id: id('m'),
      kind: 'event',
      sentAt: trip.lastActivityAt,
      text: `${user.fullName} đã tạo chuyến đi`,
    },
  ];
  return trip;
};

export const tripHandlers = [
  http.get(api(ENDPOINTS.HOME), async () => {
    const user = me();
    if (!user) return unauthorized();
    const trips = myTrips(user.id).filter(t => t.status !== 'ended');
    const invitation = db.invitations.find(i => i.inviteeId === user.id);
    const undeclared = trips.find(t => t.myDeclaration === 'none');

    const tasks: HomeFeed['tasks'] = [];
    if (invitation) {
      const names = invitation.joinedMembers.map(m => m.fullName);
      const joined =
        names.length > 1
          ? `${names.slice(0, -1).join(', ')} và ${names.at(-1)}`
          : (names[0] ?? '');
      tasks.push({
        kind: 'invitation',
        link: '/invitations',
        ctaLabel: 'Xem lời mời',
        id: `task-${invitation.id}`,
        title: `Trả lời lời mời vào “${invitation.trip.name}”`,
        description: `${invitation.inviter.fullName} mời bạn tham gia. ${joined} đã tham gia.`,
      });
    }
    if (undeclared) {
      tasks.push({
        kind: 'declaration',
        ctaLabel: 'Khai báo',
        id: `task-decl-${undeclared.id}`,
        title: `Khai báo cho ${undeclared.name}`,
        link: `/trips/${undeclared.id}?tab=declare`,
      });
    }

    const featured = trips.find(t => t.startDate) ?? null;
    const feed: HomeFeed = {
      ...HOME_EXTRAS,
      tasks,
      featured: featured && {
        ...featured,
        firstStop: featured.keptPlanCount ? 'Đền Ngọc Sơn · 07:30' : null,
        weatherNote:
          'Chiều thứ 7 có thể mưa. HarmoTrek sẽ gợi ý điểm trong nhà nếu cần.',
      },
    };
    return ok(feed);
  }),

  http.get(api(ENDPOINTS.COMMUNITY.REFERENCE_TRIPS), async () =>
    ok(REFERENCE_TRIPS)
  ),

  http.get(api(ENDPOINTS.TRIPS.LIST), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const status = new URL(request.url).searchParams.get('status');
    const q = new URL(request.url).searchParams.get('q')?.toLowerCase();
    let trips = myTrips(user.id);
    if (status === 'ended') trips = trips.filter(t => t.status === 'ended');
    if (status === 'active') trips = trips.filter(t => t.status !== 'ended');
    if (q) trips = trips.filter(t => t.name.toLowerCase().includes(q));
    return ok(trips, {
      page: 1,
      page_size: 50,
      total_page: 1,
      total: trips.length,
    });
  }),

  http.post(api(ENDPOINTS.TRIPS.LIST), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const input = await body<CreateTripInput>(request);
    const trip = createTrip(user.id, {
      name: input.name,
      description: input.description,
      coverUrl: input.coverUrl || COVER_CHOICES[0]!,
    });
    db.tripInvitations[trip.id] = input.inviteeIds.map(uid => ({
      id: id('pi'),
      kind: 'user' as const,
      label: findUser(uid)?.fullName ?? uid,
      expiresAt: new Date(Date.now() + 7 * 86_400_000).toISOString(),
    }));
    persist();
    return ok(trip);
  }),

  // UC-05-0001: the text becomes the first private request in the new
  // trip's conversation (processed as UC-05-0007), then the trip screen opens.
  http.post(api(ENDPOINTS.TRIPS.QUICK), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const { idea } = await body<QuickCreateTripInput>(request);
    const text = idea?.trim();
    if (!text) {
      return fail(400, 'Hãy nhập nội dung muốn bắt đầu.', 'VALIDATION', {
        idea: ['Hãy nhập nội dung muốn bắt đầu'],
      });
    }
    const name = text.length > 40 ? `${text.slice(0, 40).trim()}…` : text;
    const trip = createTrip(user.id, {
      name: name.replace(/^./, c => c.toUpperCase()),
    });
    db.messages[trip.id]!.push({
      id: id('m'),
      command: text,
      kind: 'private_request',
      sentAt: new Date().toISOString(),
      reply: {
        type: 'text',
        text: 'HarmoTrek đã ghi nhận ý tưởng của bạn. Khai báo yêu cầu ở tab Khai báo để nhận gợi ý phương án hợp ý cả nhóm.',
      },
    });
    persist();
    return ok(trip);
  }),

  http.get(api(ENDPOINTS.TRIPS.DETAIL(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripFor(user.id, params.tripId as string);
    return trip ? ok(trip) : notFound();
  }),

  http.patch(
    api(ENDPOINTS.TRIPS.DETAIL(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripFor(user.id, params.tripId as string);
      if (!trip) return notFound();
      if (trip.myRole === 'member') {
        return fail(
          403,
          'Chỉ Trưởng nhóm và Phó nhóm sửa được thông tin chuyến đi.',
          'FORBIDDEN'
        );
      }
      Object.assign(trip, await body<TripInfoInput>(request));
      persist();
      return ok(trip);
    }
  ),

  http.get(api(ENDPOINTS.TRIPS.MEMBERS(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripFor(user.id, params.tripId as string);
    return trip ? ok(db.members[trip.id] ?? []) : notFound();
  }),

  http.delete(
    api(ENDPOINTS.TRIPS.MEMBER(':tripId', ':userId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripFor(user.id, params.tripId as string);
      if (!trip) return notFound();
      const list = db.members[trip.id] ?? [];
      const target = list.find(m => m.user.id === params.userId);
      if (
        trip.myRole === 'member' ||
        (trip.myRole === 'deputy' && target?.role !== 'member')
      ) {
        return fail(403, 'Phó nhóm chỉ loại được thành viên.', 'FORBIDDEN');
      }
      db.members[trip.id] = list.filter(m => m.user.id !== params.userId);
      trip.members = trip.members.filter(m => m.id !== params.userId);
      db.membership[params.userId as string] = (
        db.membership[params.userId as string] ?? []
      ).filter(t => t !== trip.id);
      db.messages[trip.id]?.push({
        id: id('m'),
        kind: 'event',
        sentAt: new Date().toISOString(),
        text: `${user.fullName} đã loại ${target?.user.fullName} khỏi chuyến đi`,
      });
      persist();
      return ok(null);
    }
  ),

  http.patch(
    api(ENDPOINTS.TRIPS.MEMBER(':tripId', ':userId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripFor(user.id, params.tripId as string);
      if (!trip) return notFound();
      if (trip.myRole !== 'leader') {
        return fail(403, 'Chỉ Trưởng nhóm chuyển được vai trò.', 'FORBIDDEN');
      }
      const { role } = await body<{ role: GroupRole }>(request);
      const list = db.members[trip.id] ?? [];
      const target = list.find(m => m.user.id === params.userId);
      if (!target) return notFound();
      if (role === 'leader') {
        // Handing over: the old leader becomes Phó nhóm.
        list.forEach(m => m.role === 'leader' && (m.role = 'deputy'));
        trip.myRole = 'deputy';
      }
      target.role = role;
      persist();
      return ok(target);
    }
  ),

  http.post(api(ENDPOINTS.TRIPS.LEAVE(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripFor(user.id, params.tripId as string);
    if (!trip) return notFound();
    const list = db.members[trip.id] ?? [];
    if (trip.myRole === 'leader' && list.length > 1) {
      return fail(
        409,
        'Bạn đang là Trưởng nhóm. Hãy chuyển vai trò Trưởng nhóm cho một thành viên khác trước khi rời chuyến đi.',
        'LEADER_MUST_HAND_OVER'
      );
    }
    db.members[trip.id] = list.filter(m => m.user.id !== user.id);
    db.membership[user.id] = (db.membership[user.id] ?? []).filter(
      t => t !== trip.id
    );
    persist();
    return ok(null);
  }),

  http.post(api(ENDPOINTS.TRIPS.ARCHIVE(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripFor(user.id, params.tripId as string);
    if (!trip) return notFound();
    if (trip.myRole !== 'leader') {
      return fail(403, 'Chỉ Trưởng nhóm lưu trữ được chuyến đi.', 'FORBIDDEN');
    }
    trip.status = 'ended';
    persist();
    return ok(trip);
  }),

  http.get(api(ENDPOINTS.TRIPS.INVITATIONS(':tripId')), async ({ params }) =>
    ok(db.tripInvitations[params.tripId as string] ?? [])
  ),

  http.post(
    api(ENDPOINTS.TRIPS.INVITATIONS(':tripId')),
    async ({ params, request }) => {
      const { userIds } = await body<{ userIds: string[] }>(request);
      const list = (db.tripInvitations[params.tripId as string] ??= []);
      userIds.forEach(uid =>
        list.push({
          id: id('pi'),
          kind: 'user',
          label: findUser(uid)?.fullName ?? uid,
          expiresAt: new Date(Date.now() + 7 * 86_400_000).toISOString(),
        })
      );
      persist();
      return ok(list);
    }
  ),

  http.delete(
    api(ENDPOINTS.TRIPS.INVITATION(':tripId', ':invitationId')),
    async ({ params }) => {
      const tripId = params.tripId as string;
      db.tripInvitations[tripId] = (db.tripInvitations[tripId] ?? []).filter(
        i => i.id !== params.invitationId
      );
      persist();
      return ok(null);
    }
  ),

  http.post(api(ENDPOINTS.TRIPS.INVITE_LINK(':tripId')), async () => {
    const code = Math.random().toString(36).slice(2, 7).toUpperCase();
    return ok({
      code,
      url: `${window.location.origin}/invite/${code}`,
      expiresAt: new Date(Date.now() + 7 * 86_400_000).toISOString(),
    });
  }),

  http.get(api(ENDPOINTS.TRIPS.LEDGER_SUMMARY(':tripId')), async ({ params }) =>
    ok(
      db.ledger[params.tripId as string] ?? {
        fundBalance: 0,
        expenseCount: 0,
        expenseTotal: 0,
        fundHolder: null,
        contributedCount: 0,
        memberCount: db.members[params.tripId as string]?.length ?? 1,
      }
    )
  ),

  http.get(api(ENDPOINTS.TRIPS.PLANS(':tripId')), async ({ params }) =>
    ok(db.plans[params.tripId as string] ?? [])
  ),

  http.get(
    api(ENDPOINTS.TRIPS.PLAN_ITINERARY(':tripId', ':planId')),
    async ({ params }) => {
      const plan = db.plans[params.tripId as string]?.find(
        p => p.id === params.planId
      );
      if (!plan)
        return fail(404, 'Không tìm thấy phương án.', 'PLAN_NOT_FOUND');
      return ok({ plan, days: db.itineraries[plan.id] ?? [] });
    }
  ),
];
