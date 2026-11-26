import type { ItineraryStop } from '@/modules/plans/types';
import type {
  LiveTrip,
  Adjustment,
  Alternative,
  AdjustmentReason,
  TrackingSettings,
  AlternativesResult,
} from '@/modules/tracking/types';

import { http, HttpResponse } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';
import { DEFAULT_TRACKING } from '@/modules/tracking/types';

import { PLACES } from '../fixtures/places';
import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';

const me = () => findUser(session.userId());
const tripOf = (userId: string, tripId: string) =>
  db.trips.find(t => t.id === tripId && db.membership[userId]?.includes(t.id));
const notMember = () =>
  fail(403, 'Bạn không còn trong chuyến đi này.', 'NOT_A_MEMBER');
const today = () => new Date().toISOString().slice(0, 10);
const nowHm = () => new Date().toTimeString().slice(0, 5);
const toMin = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5));
const fromMin = (m: number) =>
  `${String(Math.floor(m / 60) % 24).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;

const trackingOf = (userId: string) =>
  (db.tracking[userId] ??= { arrived: {}, settings: { ...DEFAULT_TRACKING } });

const finalizedPlan = (tripId: string) =>
  db.plans[tripId]?.find(p => p.finalized && !p.deleted);

const REASON: Record<AdjustmentReason, string> = {
  weather: 'Trời mưa',
  other: 'Lý do khác',
  tired: 'Mệt, muốn nghỉ',
  late: 'Cả nhóm đang trễ',
  closed: 'Địa điểm đóng cửa',
};

/** Private alternatives per user, until one is sent (UC-08-0003 step 5). */
const drafts = new Map<
  string,
  {
    date: string;
    scope: string;
    items: (Alternative & { stops: ItineraryStop[] })[];
  }
>();

const syncChat = (tripId: string, adj: Adjustment) =>
  db.messages[tripId]?.forEach(m => {
    if (m.kind === 'adjustment' && m.adjustment.id === adj.id)
      m.adjustment = { ...m.adjustment, status: adj.status };
  });

const postEvent = (tripId: string, text: string) =>
  (db.messages[tripId] ??= []).push({
    text,
    id: id('m'),
    kind: 'event',
    sentAt: new Date().toISOString(),
  });

export const trackingHandlers = [
  // UC-08-0001: today's effective itinerary + my progress + proposals.
  http.get(api(ENDPOINTS.TRIPS.LIVE(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripOf(user.id, params.tripId as string);
    if (!trip) return notMember();
    const plan = finalizedPlan(trip.id);
    if (!plan)
      return fail(
        409,
        'Chuyến đi chưa có lịch trình đang áp dụng.',
        'NO_ITINERARY'
      );
    const days = db.itineraries[plan.id] ?? [];
    const t = trackingOf(user.id);
    const live: LiveTrip = {
      days,
      planId: plan.id,
      settings: t.settings,
      planLabel: plan.label,
      planTitle: plan.title,
      arrived: t.arrived[trip.id] ?? [],
      todayIndex: days.findIndex(d => d.date === today()),
      adjustments: [...(db.adjustments[trip.id] ?? [])].reverse(),
    };
    return ok(live);
  }),

  http.get(api(ENDPOINTS.USERS.TRACKING_SETTINGS), async () => {
    const user = me();
    if (!user) return unauthorized();
    return ok(trackingOf(user.id).settings);
  }),

  // UC-08-0002 step 4: validate and save for this user only.
  http.put(api(ENDPOINTS.USERS.TRACKING_SETTINGS), async ({ request }) => {
    const user = me();
    if (!user) return unauthorized();
    const input = await body<TrackingSettings>(request);
    if (
      ![50, 100, 300].includes(input.radiusM) ||
      ![10, 15, 30].includes(input.remindMinutes)
    ) {
      return fail(400, 'Giá trị không hợp lệ.', 'VALIDATION');
    }
    trackingOf(user.id).settings = {
      gps: !!input.gps,
      hints: !!input.hints,
      radiusM: input.radiusM,
      remindMinutes: input.remindMinutes,
    };
    persist();
    return ok(trackingOf(user.id).settings);
  }),

  // UC-08-0001 3.1: "Tôi đã đến" when the location signal is not reliable.
  http.post(
    api(ENDPOINTS.TRIPS.ARRIVALS(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (trip.status === 'ended')
        return fail(409, 'Chuyến đi đã kết thúc.', 'TRIP_ENDED');
      const { stopId } = await body<{ stopId: string }>(request);
      const list = (trackingOf(user.id).arrived[trip.id] ??= []);
      if (!list.includes(stopId)) list.push(stopId);
      persist();
      return ok(list);
    }
  ),

  // UC-08-0003 steps 4-5: scope + checked alternatives, private to the sender.
  http.post(
    api(ENDPOINTS.TRIPS.ADJUSTMENT_ALTERNATIVES(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (trip.status !== 'ongoing')
        return fail(
          409,
          'Chỉ gửi đề xuất khi chuyến đi đang diễn ra.',
          'NOT_ONGOING'
        );
      const { note, reason, stopId } = await body<{
        note?: string;
        stopId: string;
        reason: AdjustmentReason;
      }>(request);
      if (note && /(không biết|chưa rõ)/i.test(note)) {
        return fail(
          422,
          'Bạn muốn đổi điểm nào? Hãy chọn một điểm hoặc nêu rõ điều muốn đổi.',
          'NEED_DETAIL'
        );
      }
      const plan = finalizedPlan(trip.id)!;
      const days = db.itineraries[plan.id] ?? [];
      const day =
        days.find(d => d.stops.some(s => s.id === stopId)) ?? days[0]!;
      const i = Math.max(
        0,
        day.stops.findIndex(s => s.id === stopId)
      );
      const rest = day.stops.slice(i);
      const target = rest[0]!;
      if (rest.length === 0) {
        const none: AlternativesResult = {
          items: [],
          scope: '',
          explanation: 'Hôm nay không còn chặng nào để điều chỉnh.',
        };
        return ok(none);
      }
      const scope = `Từ ${target.time} · ${rest.length} điểm còn lại`;
      const used = new Set(days.flatMap(d => d.stops.map(s => s.placeId)));
      const indoor = reason === 'weather' || reason === 'tired';
      const swap = PLACES.find(
        p =>
          !p.discontinued &&
          !used.has(p.id) &&
          (indoor ? p.category !== 'checkin' : true)
      )!;
      const shift = reason === 'late' ? 30 : 0;
      const shifted = (stops: ItineraryStop[]) =>
        stops.map(s => ({
          ...s,
          time: fromMin(toMin(s.time) + shift),
          leaveTime: s.leaveTime && fromMin(toMin(s.leaveTime) + shift),
        }));

      const items: (Alternative & { stops: ItineraryStop[] })[] = [
        {
          id: id('alt'),
          imageUrl: swap.imageUrl,
          detail: `${swap.openLabel} · ${swap.distanceM} m`,
          title: `Thay ${target.placeName} bằng ${swap.name}`,
          delta: `${swap.cost - (target.cost ?? 0) >= 0 ? '+' : ''}${Math.round((swap.cost - (target.cost ?? 0)) / 1000)}.000đ/người`,
          changes: [
            {
              kind: 'replace',
              text: `Thay ${target.placeName} (${target.time}) bằng ${swap.name}`,
            },
          ],
          stops: shifted([
            {
              ...target,
              cost: swap.cost,
              mapX: swap.mapX,
              mapY: swap.mapY,
              placeId: swap.id,
              placeName: swap.name,
              imageUrl: swap.imageUrl,
              detail: `${swap.openLabel} · ${swap.visitMinutes} phút`,
            },
            ...rest.slice(1),
          ]),
        },
        {
          id: id('alt'),
          stops: rest.slice(1),
          detail: 'Đi bộ ít hơn, có thêm thời gian nghỉ',
          title: `Bỏ ${target.placeName}, giữ các điểm sau`,
          imageUrl: rest[1]?.imageUrl ?? target.imageUrl ?? null,
          delta: `-${Math.round((target.cost ?? 0) / 1000)}.000đ/người`,
          changes: [
            { kind: 'remove', text: `Bỏ ${target.placeName} (${target.time})` },
          ],
        },
      ];
      if (shift) {
        items.unshift({
          id: id('alt'),
          stops: shifted(rest),
          delta: 'Không đổi chi phí',
          imageUrl: target.imageUrl ?? null,
          title: 'Lùi các điểm còn lại 30 phút',
          detail: 'Giữ nguyên địa điểm, đã kiểm tra giờ mở cửa',
          changes: [
            {
              kind: 'move',
              text: `Lùi ${rest.length} điểm còn lại 30 phút, bắt đầu ${fromMin(toMin(target.time) + 30)}`,
            },
          ],
        });
      }
      drafts.set(`${trip.id}:${user.id}`, { items, scope, date: day.date });
      const result: AlternativesResult = {
        scope,
        items: items.map(a => ({ ...a, stops: undefined })),
      };
      return ok(result);
    }
  ),

  // UC-08-0003 step 6: save as pending and post a summary (never the private note).
  http.post(
    api(ENDPOINTS.TRIPS.ADJUSTMENTS(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (trip.status !== 'ongoing')
        return fail(409, 'Chuyến đi không còn đang diễn ra.', 'NOT_ONGOING');
      const { note, reason, alternativeId } = await body<{
        note?: string;
        alternativeId: string;
        reason: AdjustmentReason;
      }>(request);
      const draft = drafts.get(`${trip.id}:${user.id}`);
      const alt = draft?.items.find(a => a.id === alternativeId);
      if (!draft || !alt)
        return fail(
          410,
          'Phương án thay thế đã hết hạn. Hãy tìm lại.',
          'ALTERNATIVE_GONE'
        );
      const adj: Adjustment = {
        reason,
        id: id('adj'),
        date: draft.date,
        stops: alt.stops,
        status: 'pending',
        scope: draft.scope,
        changes: alt.changes,
        author: toBrief(user),
        note: note?.trim() || null,
        createdAt: new Date().toISOString(),
      };
      (db.adjustments[trip.id] ??= []).push(adj);
      (db.messages[trip.id] ??= []).push({
        id: id('m'),
        kind: 'adjustment',
        author: toBrief(user),
        sentAt: adj.createdAt,
        adjustment: {
          id: adj.id,
          scope: adj.scope,
          status: adj.status,
          changes: adj.changes,
        },
      });
      drafts.delete(`${trip.id}:${user.id}`);
      persist();
      return ok({ ...adj, reasonLabel: REASON[reason] });
    }
  ),

  // UC-08-0004: only Trưởng nhóm; re-checked; others pending become expired.
  http.post(
    api(ENDPOINTS.TRIPS.ADJUSTMENT_APPLY(':tripId', ':adjId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (trip.myRole !== 'leader')
        return fail(403, 'Chỉ Trưởng nhóm áp dụng được đề xuất.', 'FORBIDDEN');
      const list = db.adjustments[trip.id] ?? [];
      const adj = list.find(a => a.id === params.adjId);
      if (!adj) return fail(404, 'Không tìm thấy đề xuất.', 'NOT_FOUND');
      if (adj.status !== 'pending' || trip.status !== 'ongoing') {
        return fail(
          409,
          'Đề xuất đã hết hiệu lực. Hãy gửi đề xuất mới từ lịch hiện tại.',
          'ADJUSTMENT_EXPIRED'
        );
      }
      const bad = adj.stops.filter(
        s => PLACES.find(p => p.id === s.placeId)?.discontinued
      );
      if (bad.length) {
        return fail(
          409,
          `Phương án điều chỉnh không còn hợp lệ: ${bad.map(b => b.placeName).join(', ')} đã ngừng hoạt động.`,
          'ADJUSTMENT_INVALID'
        );
      }
      const plan = finalizedPlan(trip.id)!;
      const day = db.itineraries[plan.id]?.find(d => d.date === adj.date);
      if (day) {
        const firstTime = adj.stops[0]?.time ?? '99:99';
        const removedFrom = day.stops.findIndex(
          s => adj.scope.includes(s.time) || s.time >= firstTime
        );
        const kept =
          removedFrom < 0 ? day.stops : day.stops.slice(0, removedFrom);
        day.stops = [...kept, ...adj.stops].map((s, i) => ({
          ...s,
          order: i + 1,
        }));
      }
      const now = new Date().toISOString();
      adj.status = 'applied';
      adj.appliedAt = now;
      adj.appliedBy = toBrief(user);
      syncChat(trip.id, adj);
      list
        .filter(a => a.id !== adj.id && a.status === 'pending')
        .forEach(a => {
          a.status = 'expired';
          syncChat(trip.id, a);
        });
      postEvent(
        trip.id,
        `${user.fullName} đã áp dụng đề xuất của ${adj.author.fullName}: ${adj.changes.map(c => c.text).join('; ')}`
      );
      persist();
      return ok(adj);
    }
  ),

  // UC-08-0006: only Trưởng nhóm, any state but ended; no member confirmation.
  http.post(api(ENDPOINTS.TRIPS.END(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripOf(user.id, params.tripId as string);
    if (!trip) return notMember();
    if (trip.myRole !== 'leader')
      return fail(403, 'Chỉ Trưởng nhóm kết thúc được chuyến đi.', 'FORBIDDEN');
    if (trip.status === 'ended')
      return fail(
        409,
        'Chuyến đi đã được kết thúc từ một phiên khác.',
        'TRIP_ENDED'
      );
    trip.status = 'ended';
    (db.adjustments[trip.id] ?? []).forEach(a => {
      if (a.status !== 'pending') return;
      a.status = 'expired';
      syncChat(trip.id, a);
    });
    postEvent(
      trip.id,
      `${user.fullName} đã kết thúc chuyến đi. Hội thoại và lịch trình chuyển sang chỉ xem; sổ chi tiêu vẫn mở để thanh toán.`
    );
    (db.members[trip.id] ?? [])
      .filter(m => m.user.id !== user.id)
      .forEach(m =>
        (db.notifications[m.user.id] ??= []).unshift({
          id: id('n'),
          read: false,
          kind: 'trip_updated',
          link: `/trips/${trip.id}`,
          createdAt: new Date().toISOString(),
          text: `Trưởng nhóm đã kết thúc **${trip.name}**`,
        })
      );
    persist();
    return ok(trip);
  }),

  // UC-08-0005: iCalendar of the effective itinerary; members only.
  http.get(api(ENDPOINTS.TRIPS.ICS(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripOf(user.id, params.tripId as string);
    if (!trip) return notMember();
    const plan = finalizedPlan(trip.id);
    if (!plan)
      return fail(
        409,
        'Chuyến đi chưa có lịch trình đang áp dụng.',
        'NO_ITINERARY'
      );
    const stamp = (date: string, hm: string) =>
      `${date.replace(/-/g, '')}T${hm.replace(':', '')}00`;
    const esc = (v: string) => v.replace(/[,;\\]/g, m => `\\${m}`);
    const events = (db.itineraries[plan.id] ?? []).flatMap(d =>
      d.stops.map(s =>
        [
          'BEGIN:VEVENT',
          `UID:${s.id}-${d.date}@harmotrek`,
          `DTSTAMP:${stamp(today(), nowHm())}`,
          `DTSTART;TZID=Asia/Ho_Chi_Minh:${stamp(d.date, s.time)}`,
          `DTEND;TZID=Asia/Ho_Chi_Minh:${stamp(d.date, s.leaveTime ?? fromMin(toMin(s.time) + 30))}`,
          `SUMMARY:${esc(s.placeName)}`,
          `DESCRIPTION:${esc(`${trip.name} · ${s.detail}`)}`,
          'END:VEVENT',
        ].join('\r\n')
      )
    );
    const ics = [
      'BEGIN:VCALENDAR',
      'VERSION:2.0',
      'PRODID:-//HarmoTrek//VI',
      `X-WR-CALNAME:${esc(trip.name)}`,
      ...events,
      'END:VCALENDAR',
    ].join('\r\n');
    return new HttpResponse(ics, {
      headers: { 'Content-Type': 'text/calendar; charset=utf-8' },
    });
  }),
];
