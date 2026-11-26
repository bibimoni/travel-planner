import type { ItineraryDay } from '@/modules/plans/types';
import type { StoredReference } from '../fixtures/referenceTrips';
import type {
  Theme,
  DurationKey,
  ProposalInput,
  PlaceProposal,
  PublishableTrip,
  ReferenceTripCard,
  ReferenceTripDetail,
} from '@/modules/community/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { createTrip } from './trips';
import { PLACES } from '../fixtures/places';
import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

const me = () => findUser(session.userId());
const fold = (v: string) =>
  v.normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/g, 'd').toLowerCase();

const live = () => db.referenceTrips.filter(r => !r.removedAt);
const gone = () =>
  fail(410, 'Chuyến đi tham khảo này không còn công khai.', 'REFERENCE_GONE');

/** Public shape: never members, messages or private requests (FR-68, NFR-04). */
const toCard = (r: StoredReference, userId?: string): ReferenceTripCard => {
  const stops = r.days.flatMap(d => d.stops);
  return {
    id: r.id,
    title: r.title,
    themes: r.themes,
    author: r.author,
    coverUrl: r.coverUrl,
    duration: r.duration,
    location: r.location,
    walkingKm: r.walkingKm,
    stopCount: stops.length,
    dayCount: r.days.length,
    description: r.description,
    mine: r.author.id === userId,
    durationLabel: r.durationLabel,
    costPerPerson: r.costPerPerson,
    route: stops.map(s => s.name).slice(0, 4),
  };
};

/** Trips of mine with an effective itinerary (UC-09-0002 pre-condition). */
const publishable = (userId: string): PublishableTrip[] =>
  db.trips
    .filter(t => db.membership[userId]?.includes(t.id) && !t.archived)
    .flatMap(t => {
      const plan = db.plans[t.id]?.find(p => p.finalized && !p.deleted);
      if (!plan) return [];
      const days = db.itineraries[plan.id] ?? [];
      return [
        {
          name: t.name,
          tripId: t.id,
          status: t.status,
          coverUrl: t.coverUrl,
          dayCount: days.length,
          publicId: live().find(r => r.sourceTripId === t.id)?.id ?? null,
          stops: days.flatMap((d, di) =>
            d.stops.map(s => ({ day: di + 1, time: s.time, name: s.placeName }))
          ),
        },
      ];
    })
    .sort(
      (a, b) =>
        (a.status === 'ended' ? -1 : 0) - (b.status === 'ended' ? -1 : 0)
    );

export const communityHandlers = [
  // UC-09-0004: public list, filter by theme, place, duration or keyword.
  http.get(api(ENDPOINTS.COMMUNITY.REFERENCE_TRIPS), async ({ request }) => {
    const user = me();
    const u = new URL(request.url).searchParams;
    const q = fold(u.get('q') ?? '');
    const themes = (u.get('themes')?.split(',').filter(Boolean) ??
      []) as Theme[];
    const places = u.get('places')?.split(',').filter(Boolean) ?? [];
    const location = u.get('location');
    const duration = u.get('duration') as null | DurationKey;
    const limit = Number(u.get('limit') ?? 0);
    const list = live().filter(
      r =>
        (!themes.length || themes.some(t => r.themes.includes(t))) &&
        (!duration || r.duration === duration) &&
        (!location || r.location === location) &&
        places.every(pid =>
          r.days.some(d => d.stops.some(s => s.placeId === pid))
        ) &&
        (!q ||
          fold(r.title).includes(q) ||
          fold(r.location).includes(q) ||
          r.days.some(d => d.stops.some(s => fold(s.name).includes(q))))
    );
    // Paged (?page&page_size); `limit` is a shortcut for the first page only.
    const page = Math.max(1, Number(u.get('page') ?? 1));
    const pageSize = limit || Math.min(50, Number(u.get('page_size') ?? 12));
    const totalPage = Math.max(1, Math.ceil(list.length / pageSize));
    return ok(
      list
        .slice((page - 1) * pageSize, page * pageSize)
        .map(r => toCard(r, user?.id)),
      { page, pageSize, totalPage, total: list.length }
    );
  }),

  http.get(
    api(ENDPOINTS.COMMUNITY.REFERENCE_TRIP(':id')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const r = db.referenceTrips.find(x => x.id === params.id);
      if (!r || r.removedAt) return gone();
      const detail: ReferenceTripDetail = {
        ...toCard(r, user.id),
        days: r.days,
        publishedAt: r.publishedAt,
      };
      return ok(detail);
    }
  ),

  http.get(api(ENDPOINTS.COMMUNITY.PUBLISHABLE), async () => {
    const user = me();
    if (!user) return unauthorized();
    return ok(publishable(user.id));
  }),

  // UC-09-0002: any member; one public reference per trip; a snapshot of the itinerary.
  http.post(api(ENDPOINTS.COMMUNITY.REFERENCE_TRIPS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const input = await body<{
      title: string;
      tripId: string;
      themes: Theme[];
      description?: string;
    }>(request);
    const src = publishable(user.id).find(p => p.tripId === input.tripId);
    if (!src)
      return fail(
        403,
        'Chỉ đăng được chuyến đi bạn tham gia và đã có lịch trình.',
        'NOT_PUBLISHABLE'
      );
    if (src.publicId) {
      return fail(
        409,
        'Chuyến đi này đã có một chuyến đi tham khảo đang công khai.',
        'ALREADY_PUBLIC',
        { publicId: [src.publicId] }
      );
    }
    if (!input.title?.trim())
      return fail(400, 'Đặt tên cho chuyến đi tham khảo.', 'VALIDATION', {
        title: ['Đặt tên cho chuyến đi tham khảo'],
      });
    const trip = db.trips.find(t => t.id === input.tripId)!;
    const plan = db.plans[trip.id]!.find(p => p.finalized)!;
    const days = db.itineraries[plan.id] ?? [];
    const ref: StoredReference = {
      id: id('ref'),
      author: toBrief(user),
      sourceTripId: trip.id,
      coverUrl: trip.coverUrl,
      location: trip.location,
      title: input.title.trim(),
      walkingKm: plan.walkingKm,
      themes: input.themes ?? [],
      costPerPerson: plan.costPerPerson,
      publishedAt: new Date().toISOString(),
      duration: days.length > 1 ? 'multi' : 'one',
      description: input.description?.trim() || '',
      durationLabel: days.length > 1 ? `${days.length} ngày` : '1 ngày',
      days: days.map((d, i) => ({
        label: `Ngày ${i + 1}`,
        stops: d.stops.map(s => ({
          id: id('rs'),
          time: s.time,
          detail: s.detail,
          name: s.placeName,
          placeId: s.placeId ?? null,
          imageUrl: s.imageUrl ?? null,
        })),
      })),
    };
    db.referenceTrips.unshift(ref);
    (db.members[trip.id] ?? [])
      .filter(m => m.user.id !== user.id)
      .forEach(m =>
        (db.notifications[m.user.id] ??= []).unshift({
          id: id('n'),
          read: false,
          kind: 'trip_updated',
          createdAt: ref.publishedAt,
          link: `/community/${ref.id}`,
          text: `**${user.fullName}** đã đăng **${trip.name}** làm chuyến đi tham khảo`,
        })
      );
    persist();
    return ok(toCard(ref, user.id));
  }),

  // UC-09-0003: only the author; the source trip is untouched.
  http.delete(
    api(ENDPOINTS.COMMUNITY.REFERENCE_TRIP(':id')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const r = db.referenceTrips.find(x => x.id === params.id);
      if (!r || r.removedAt) return gone();
      if (r.author.id !== user.id)
        return fail(
          403,
          'Chỉ tác giả gỡ được chuyến đi tham khảo.',
          'FORBIDDEN'
        );
      r.removedAt = new Date().toISOString();
      persist();
      return ok(null);
    }
  ),

  // UC-09-0005: new trip (I am Trưởng nhóm) with one kept plan from the reference.
  http.post(
    api(ENDPOINTS.COMMUNITY.REFERENCE_USE(':id')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const r = db.referenceTrips.find(x => x.id === params.id);
      if (!r || r.removedAt) return gone();
      const trip = createTrip(user.id, {
        name: r.title,
        coverUrl: r.coverUrl,
        location: r.location,
        description:
          r.description || `Bắt đầu từ chuyến đi tham khảo: ${r.title}.`,
      });
      const dropped: string[] = [];
      const days: ItineraryDay[] = r.days.map((d, di) => ({
        date: new Date(Date.now() + (14 + di) * 86_400_000)
          .toISOString()
          .slice(0, 10),
        stops: d.stops
          .filter(s => {
            const off =
              s.placeId && PLACES.find(p => p.id === s.placeId)?.discontinued;
            if (off) dropped.push(s.name);
            return !off;
          })
          .map((s, i) => {
            const p = PLACES.find(x => x.id === s.placeId);
            return {
              id: id('st'),
              order: i + 1,
              time: s.time,
              cost: p?.cost,
              detail: s.detail,
              placeName: s.name,
              imageUrl: s.imageUrl,
              placeId: s.placeId ?? undefined,
              mapX: p?.mapX ?? 25 + ((i * 17) % 55),
              mapY: p?.mapY ?? 25 + ((i * 23) % 50),
            };
          }),
      }));
      const plan = {
        label: 'A',
        fitScore: 0,
        id: id('plan'),
        title: r.title,
        dayCount: days.length,
        keptBy: toBrief(user),
        walkingKm: r.walkingKm ?? 0,
        costPerPerson: r.costPerPerson,
        stopCount: days.reduce((n, d) => n + d.stops.length, 0),
      };
      db.plans[trip.id] = [plan];
      db.itineraries[plan.id] = days;
      trip.keptPlanCount = 1;
      (db.messages[trip.id] ??= []).push({
        id: id('m'),
        kind: 'event',
        sentAt: new Date().toISOString(),
        text: `Phương án A được tạo từ chuyến đi tham khảo "${r.title}"${dropped.length ? `. Đã bỏ địa điểm ngừng hoạt động: ${dropped.join(', ')}` : ''}`,
      });
      persist();
      return ok(trip);
    }
  ),

  // UC-09-0001 4.1: my proposals and their state, newest first, paged.
  http.get(api(ENDPOINTS.COMMUNITY.MY_PROPOSALS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const u = new URL(request.url).searchParams;
    const status = u.get('status');
    const all = (db.proposals[user.id] ?? []).filter(
      p => !status || p.status === status
    );
    const page = Math.max(1, Number(u.get('page') ?? 1));
    const pageSize = Math.min(50, Number(u.get('page_size') ?? 20));
    return ok(all.slice((page - 1) * pageSize, page * pageSize), {
      page,
      pageSize,
      total: all.length,
      totalPage: Math.max(1, Math.ceil(all.length / pageSize)),
    });
  }),

  http.get(api(ENDPOINTS.COMMUNITY.PROPOSAL(':id')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const p = db.proposals[user.id]?.find(x => x.id === params.id);
    return p ? ok(p) : fail(404, 'Không tìm thấy đề xuất.', 'NOT_FOUND');
  }),

  http.post(api(ENDPOINTS.COMMUNITY.PROPOSALS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const input = await body<ProposalInput>(request);
    const details: Record<string, string[]> = {};
    if (!input.name?.trim()) details.name = ['Nhập tên địa điểm'];
    if (!input.address?.trim()) details.address = ['Nhập địa chỉ'];
    if (!input.photoUrl) details.photoUrl = ['Cần một ảnh bạn tự chụp'];
    if (input.mapX == null || input.mapY == null)
      details.mapX = ['Gắn vị trí trên bản đồ'];
    if (Object.keys(details).length)
      return fail(400, 'Đề xuất còn thiếu thông tin.', 'VALIDATION', details);
    // A duplicate of a proposal still waiting is not saved (exception at step 4).
    const dup = Object.values(db.proposals)
      .flat()
      .find(p => p.status === 'pending' && fold(p.name) === fold(input.name));
    if (dup)
      return fail(
        409,
        `Địa điểm này đang có một đề xuất chờ duyệt: ${dup.name}.`,
        'DUPLICATE',
        { name: [`Đã có đề xuất chờ duyệt: ${dup.name}`] }
      );
    const proposal: PlaceProposal = {
      ...input,
      id: id('pp'),
      reason: null,
      status: 'pending',
      createdAt: new Date().toISOString(),
    };
    (db.proposals[user.id] ??= []).unshift(proposal);
    persist();
    return ok(proposal);
  }),

  // UC-09-0001 4.2: fix a "cần bổ sung" proposal and send it back to review.
  http.put(
    api(ENDPOINTS.COMMUNITY.PROPOSAL(':id')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const p = db.proposals[user.id]?.find(x => x.id === params.id);
      if (!p) return fail(404, 'Không tìm thấy đề xuất.', 'NOT_FOUND');
      if (p.status !== 'needs_info')
        return fail(
          409,
          'Chỉ đề xuất cần bổ sung mới gửi lại được.',
          'NOT_EDITABLE'
        );
      const input = await body<ProposalInput>(request);
      if (!input.photoUrl)
        return fail(400, 'Cần một ảnh bạn tự chụp.', 'VALIDATION', {
          photoUrl: ['Cần một ảnh bạn tự chụp'],
        });
      Object.assign(p, input, { reason: null, status: 'pending' });
      persist();
      return ok(p);
    }
  ),
];
