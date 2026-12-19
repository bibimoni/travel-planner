import type { HomeFeed } from '@/modules/home/types';
import type { GroupRole } from '@/shared/types/domain';
import type {
  Trip,
  InviteResult,
  TripInfoInput,
  CreateTripInput,
  QuickCreateTripInput,
} from '@/modules/trips/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, toBrief, findUser, HOME_EXTRAS } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

const me = () => findUser(session.userId());

const myTrips = (userId: string) =>
  db.trips.filter(t => db.membership[userId]?.includes(t.id));

const tripFor = (userId: string, tripId: string) =>
  myTrips(userId).find(t => t.id === tripId);

const MAX_MEMBERS = 12;

/** UC-03-0006 step 2: why this trip cannot be archived yet (null = it can). */
const archiveBlockedReason = (tripId: string) => {
  const trip = db.trips.find(t => t.id === tripId);
  if (!trip) return 'Không tìm thấy chuyến đi.';
  if (trip.archived) return 'Chuyến đi đã được lưu trữ.';
  if (trip.status !== 'ended') {
    return 'Chuyến đi chưa kết thúc. Hãy kết thúc chuyến đi và quyết toán trước khi lưu trữ.';
  }
  const ledger = db.ledger[tripId];
  if (ledger && ledger.fundBalance !== 0) {
    return 'Sổ chi tiêu chưa thanh toán xong: còn thành viên có số dư khác không hoặc khoản chuyển chờ xác nhận.';
  }
  return null;
};

const notFound = () =>
  fail(
    404,
    'Không tìm thấy chuyến đi hoặc bạn không còn trong chuyến đi này.',
    'TRIP_NOT_FOUND'
  );

export const createTrip = (
  userId: string,
  input: Partial<Trip> & { name: string }
): Trip => {
  const user = findUser(userId)!;
  const trip: Trip = {
    id: id('t'),
    endDate: null,
    coverUrl: null,
    startDate: null,
    description: '',
    archived: false,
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

/** Home hero line for the seeded trips (the plans inside keep their sample places). */
const FIRST_STOP: Record<string, string> = {
  't-hoguom': 'Ga Lào Cai · 06:00',
  't-phoco': 'Đồi chè Cầu Đất · 05:30',
};

export const tripHandlers = [
  // Image upload (cover photos). Gin stores the file and returns its URL;
  // the mock returns it as a data URL so it survives a reload.
  http.post(api(ENDPOINTS.UPLOADS.IMAGE), async ({ request }) => {
    if (!me()) return unauthorized();
    const file = (await request.formData()).get('file');
    if (!(file instanceof File)) {
      return fail(400, 'Không nhận được tệp ảnh.', 'VALIDATION');
    }
    if (file.size > 10 * 1024 * 1024) {
      return fail(413, 'Ảnh lớn hơn 10 MB.', 'FILE_TOO_LARGE');
    }
    const bytes = new Uint8Array(await file.arrayBuffer());
    let bin = '';
    for (let i = 0; i < bytes.length; i += 0x8000) {
      bin += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
    }
    return ok({ url: `data:${file.type};base64,${btoa(bin)}` });
  }),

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
        link: `/trips/${undeclared.id}/declare`,
        title: `Khai báo cho ${undeclared.name}`,
      });
    }

    const featured = trips.find(t => t.startDate) ?? null;
    const feed: HomeFeed = {
      ...HOME_EXTRAS,
      tasks,
      featured: featured && {
        ...featured,
        firstStop: featured.keptPlanCount
          ? (FIRST_STOP[featured.id] ?? null)
          : null,
        weatherNote: `${featured.location.split(',')[0]} chiều nay có thể mưa. HarmoTrek sẽ gợi ý điểm trong nhà nếu cần.`,
      },
    };
    return ok(feed);
  }),

  http.get(api(ENDPOINTS.TRIPS.LIST), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const status = new URL(request.url).searchParams.get('status');
    const q = new URL(request.url).searchParams.get('q')?.toLowerCase();
    let trips = myTrips(user.id);
    // Archived trips leave the active list and show with the ended ones (UC-03-0006, UC-05-0003 4.1).
    if (status === 'ended')
      trips = trips.filter(t => t.status === 'ended' || t.archived);
    if (status === 'active')
      trips = trips.filter(t => t.status !== 'ended' && !t.archived);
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
      endDate: input.endDate || null,
      coverUrl: input.coverUrl ?? null,
      startDate: input.startDate || null,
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
    return trip
      ? ok({ ...trip, archiveBlockedReason: archiveBlockedReason(trip.id) })
      : notFound();
  }),

  // UC-03-0001: only Trưởng nhóm / Phó nhóm; name must not be empty (FR-93).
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
      if (trip.archived || trip.status === 'ended') {
        return fail(
          409,
          'Chuyến đi đã kết thúc hoặc được lưu trữ nên không sửa được.',
          'READ_ONLY'
        );
      }
      const input = await body<TripInfoInput>(request);
      if (!input.name?.trim()) {
        return fail(400, 'Tên chuyến đi không được để trống.', 'VALIDATION', {
          name: ['Đặt tên cho chuyến đi'],
        });
      }
      Object.assign(trip, {
        name: input.name,
        description: input.description,
        endDate: input.endDate || null,
        coverUrl: input.coverUrl ?? null,
        startDate: input.startDate || null,
      });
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

  // UC-03-0004: Trưởng nhóm removes anyone; Phó nhóm only plain members.
  http.delete(
    api(ENDPOINTS.TRIPS.MEMBER(':tripId', ':userId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripFor(user.id, params.tripId as string);
      if (!trip) return notFound();
      const list = db.members[trip.id] ?? [];
      const target = list.find(m => m.user.id === params.userId);
      if (!target)
        return fail(
          404,
          'Thành viên không còn trong chuyến đi.',
          'NOT_A_MEMBER'
        );
      if (trip.archived)
        return fail(
          409,
          'Chuyến đi đã lưu trữ nên không thay đổi được.',
          'READ_ONLY'
        );
      const allowed =
        trip.myRole === 'leader'
          ? target.role !== 'leader'
          : trip.myRole === 'deputy' && target.role === 'member';
      if (!allowed) {
        return fail(
          403,
          'Phó nhóm chỉ loại được thành viên thường, không loại được Phó nhóm khác hay Trưởng nhóm.',
          'FORBIDDEN'
        );
      }
      db.members[trip.id] = list.filter(m => m.user.id !== params.userId);
      trip.members = trip.members.filter(m => m.id !== params.userId);
      const uid = params.userId as string;
      db.membership[uid] = (db.membership[uid] ?? []).filter(
        t => t !== trip.id
      );
      (db.notifications[uid] ??= []).unshift({
        id: id('n'),
        read: false,
        link: '/home',
        kind: 'trip_updated',
        createdAt: new Date().toISOString(),
        text: `Bạn không còn trong chuyến đi **${trip.name}**`,
      });
      db.messages[trip.id]?.push({
        id: id('m'),
        kind: 'event',
        sentAt: new Date().toISOString(),
        text: `${user.fullName} đã loại ${target.user.fullName} khỏi chuyến đi`,
      });
      persist();
      return ok(null);
    }
  ),

  // UC-03-0005: only Trưởng nhóm; always exactly one Trưởng nhóm.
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
      if (!target)
        return fail(404, 'Thành viên không còn trong nhóm.', 'NOT_A_MEMBER');
      if (role === 'leader') {
        // Handing over: the old leader becomes Phó nhóm.
        list.forEach(m => m.role === 'leader' && (m.role = 'deputy'));
        trip.myRole = 'deputy';
      }
      target.role = role;
      (db.notifications[target.user.id] ??= []).unshift({
        id: id('n'),
        read: false,
        kind: 'trip_updated',
        link: `/trips/${trip.id}`,
        createdAt: new Date().toISOString(),
        text: `Vai trò của bạn trong **${trip.name}** giờ là ${
          { deputy: 'Phó nhóm', member: 'Thành viên', leader: 'Trưởng nhóm' }[
            role
          ]
        }`,
      });
      persist();
      return ok(target);
    }
  ),

  // UC-03-0003.
  http.post(api(ENDPOINTS.TRIPS.LEAVE(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripFor(user.id, params.tripId as string);
    if (!trip) return notFound();
    const list = db.members[trip.id] ?? [];
    if (list.length === 1) {
      return fail(
        409,
        'Bạn là thành viên duy nhất của chuyến đi. Hãy lưu trữ chuyến đi thay vì rời.',
        'ONLY_MEMBER'
      );
    }
    if (trip.myRole === 'leader') {
      return fail(
        409,
        'Bạn đang là Trưởng nhóm. Hãy chuyển vai trò Trưởng nhóm cho một thành viên khác trước khi rời chuyến đi.',
        'LEADER_MUST_HAND_OVER'
      );
    }
    db.members[trip.id] = list.filter(m => m.user.id !== user.id);
    trip.members = trip.members.filter(m => m.id !== user.id);
    db.membership[user.id] = (db.membership[user.id] ?? []).filter(
      t => t !== trip.id
    );
    persist();
    return ok(null);
  }),

  // UC-03-0006: only Trưởng nhóm, and only for an ended trip whose ledger is settled.
  http.post(api(ENDPOINTS.TRIPS.ARCHIVE(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripFor(user.id, params.tripId as string);
    if (!trip) return notFound();
    if (trip.myRole !== 'leader') {
      return fail(403, 'Chỉ Trưởng nhóm lưu trữ được chuyến đi.', 'FORBIDDEN');
    }
    const reason = archiveBlockedReason(trip.id);
    if (reason) return fail(409, reason, 'CANNOT_ARCHIVE');
    trip.archived = true;
    persist();
    return ok(trip);
  }),

  http.get(api(ENDPOINTS.TRIPS.INVITATIONS(':tripId')), async ({ params }) =>
    ok(db.tripInvitations[params.tripId as string] ?? [])
  ),

  // UC-04-0001: Trưởng nhóm / Phó nhóm invite. Members and people with a pending
  // invite are skipped with a reason; the member cap is enforced.
  http.post(
    api(ENDPOINTS.TRIPS.INVITATIONS(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripFor(user.id, params.tripId as string);
      if (!trip) return notFound();
      if (trip.myRole === 'member')
        return fail(403, 'Chỉ Trưởng nhóm và Phó nhóm mời được.', 'FORBIDDEN');
      if (trip.archived || trip.status === 'ended') {
        return fail(
          409,
          'Chuyến đi đã kết thúc hoặc được lưu trữ nên không mời thêm được.',
          'READ_ONLY'
        );
      }
      const { userIds } = await body<{ userIds: string[] }>(request);
      const members = db.members[trip.id] ?? [];
      const pending = (db.tripInvitations[trip.id] ??= []);
      const result: InviteResult = { invited: [], skipped: [] };

      for (const uid of userIds) {
        const person = findUser(uid);
        if (!person) continue;
        if (members.some(m => m.user.id === uid)) {
          result.skipped.push({
            userId: uid,
            reason: 'member',
            name: person.fullName,
          });
        } else if (pending.some(i => i.userId === uid)) {
          result.skipped.push({
            userId: uid,
            reason: 'pending',
            name: person.fullName,
          });
        } else {
          result.invited.push(person.fullName);
          pending.push({
            userId: uid,
            id: id('pi'),
            kind: 'user',
            label: person.fullName,
            expiresAt: new Date(Date.now() + 7 * 86_400_000).toISOString(),
          });
        }
      }
      if (members.length + pending.length > MAX_MEMBERS) {
        pending.splice(
          pending.length - result.invited.length,
          result.invited.length
        );
        return fail(
          409,
          `Nhóm chỉ có tối đa ${MAX_MEMBERS} thành viên nên không gửi thêm lời mời được.`,
          'MEMBER_LIMIT'
        );
      }
      if (!result.invited.length && !result.skipped.length) {
        return fail(400, 'Chưa chọn ai để mời.', 'NOBODY');
      }
      persist();
      return ok(result);
    }
  ),

  // UC-04-0004: revoke; revoked invitations stay on record but cannot be accepted.
  http.delete(
    api(ENDPOINTS.TRIPS.INVITATION(':tripId', ':invitationId')),
    async ({ params }) => {
      const tripId = params.tripId as string;
      const list = db.tripInvitations[tripId] ?? [];
      if (!list.some(i => i.id === params.invitationId)) {
        return fail(
          410,
          'Lời mời không còn hiệu lực hoặc đã được trả lời.',
          'GONE'
        );
      }
      db.tripInvitations[tripId] = list.filter(
        i => i.id !== params.invitationId
      );
      persist();
      return ok(null);
    }
  ),

  // UC-04-0002: one link per trip; the leader moves its expiry, the code stays.
  http.get(api(ENDPOINTS.TRIPS.INVITE_LINK(':tripId')), async ({ params }) => {
    const link = db.inviteLinkByTrip[params.tripId as string];
    if (!link || new Date(link.expiresAt) < new Date()) return ok(null);
    return ok({
      ...link,
      url: `${window.location.origin}/invite/${link.code}`,
    });
  }),

  http.post(
    api(ENDPOINTS.TRIPS.INVITE_LINK(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const tripId = params.tripId as string;
      const trip = tripFor(user.id, tripId);
      if (!trip) return notFound();
      const { expiresInDays } = (await request.json().catch(() => ({}))) as {
        expiresInDays?: number;
      };
      if (
        trip.myRole === 'member' ||
        (expiresInDays && trip.myRole !== 'leader')
      )
        return fail(
          403,
          'Chỉ Trưởng nhóm đặt được thời hạn liên kết mời.',
          'FORBIDDEN'
        );
      const old = db.inviteLinkByTrip[tripId];
      const code =
        old?.code ?? Math.random().toString(36).slice(2, 7).toUpperCase();
      const expiresAt = new Date(
        Date.now() + (expiresInDays ?? 7) * 86_400_000
      ).toISOString();
      db.inviteLinkByTrip[tripId] = { code, expiresAt };
      db.inviteLinks[code] = {
        code,
        expired: false,
        inviter: toBrief(user),
        joinedMembers: trip.members.slice(0, 3),
        trip: {
          id: trip.id,
          name: trip.name,
          endDate: trip.endDate,
          location: trip.location,
          coverUrl: trip.coverUrl,
          startDate: trip.startDate,
        },
      };
      persist();
      return ok({
        code,
        expiresAt,
        url: `${window.location.origin}/invite/${code}`,
      });
    }
  ),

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
];
