import type { Declaration } from '@/modules/declarations/types';
import type {
  KeptPlan,
  MemberFit,
  PlanDetail,
  ItineraryDay,
  PlanSuggestion,
  SuggestionParams,
  SuggestionResult,
} from '@/modules/plans/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';
import { fieldValue } from '@/modules/declarations/format';

import { PLACES } from '../fixtures/places';
import { db, persist, toBrief, findUser } from '../db';
import { id, ok, api, body, fail, session, unauthorized } from '../http';
import { TEMPLATES, buildDays, walkingKm } from '../fixtures/planTemplates';

const me = () => findUser(session.userId());
const tripOf = (userId: string, tripId: string) =>
  db.trips.find(t => t.id === tripId && db.membership[userId]?.includes(t.id));
const notMember = () =>
  fail(403, 'Bạn không còn trong chuyến đi này.', 'NOT_A_MEMBER');
const readOnly = () =>
  fail(
    409,
    'Chuyến đi đã kết thúc nên không thay đổi phương án được.',
    'READ_ONLY'
  );
const isReadOnly = (t: { status: string; archived: boolean }) =>
  t.archived || t.status === 'ended';

const tripDates = (tripId: string) => {
  const t = db.trips.find(x => x.id === tripId);
  if (!t?.startDate) return [];
  const out: string[] = [];
  const end = new Date(t.endDate ?? t.startDate);
  for (let d = new Date(t.startDate); d <= end; d.setDate(d.getDate() + 1))
    out.push(d.toISOString().slice(0, 10));
  return out;
};

type Stored = PlanSuggestion & { days: ItineraryDay[] };
/** Results are private to the requester (FR-19); kept in memory only. */
const suggestions = new Map<string, Stored[]>();
const key = (tripId: string, userId: string) => `${tripId}:${userId}`;

const hash = (s: string) =>
  [...s].reduce((n, c) => (n * 31 + c.charCodeAt(0)) % 997, 7);

const summarise = (days: ItineraryDay[]) => ({
  dayCount: days.length,
  walkingKm: walkingKm(days),
  stopCount: days.reduce((n, d) => n + d.stops.length, 0),
  travelMinutes: days.reduce((n, d) => n + d.stops.length * 9, 0),
  costPerPerson: days.reduce(
    (n, d) => n + d.stops.reduce((s, st) => s + (st.cost ?? 0), 0),
    0
  ),
});

const memberFit = (tripId: string, planId: string): MemberFit[] =>
  (db.members[tripId] ?? []).map(m => ({
    user: m.user,
    score:
      m.declaration === 'confirmed'
        ? 66 + (hash(m.user.id + planId) % 25)
        : null,
    note:
      m.declaration === 'confirmed'
        ? null
        : 'Chưa xác nhận khai báo nên chưa được tính',
  }));

const find = (tripId: string, userId: string, planId: string) => {
  const kept = db.plans[tripId]?.find(p => p.id === planId && !p.deleted);
  if (kept)
    return { plan: kept as KeptPlan, days: db.itineraries[kept.id] ?? [] };
  const s = suggestions.get(key(tripId, userId))?.find(x => x.id === planId);
  if (s) {
    const plan: KeptPlan = {
      id: s.id,
      label: '·',
      title: s.title,
      fitScore: s.fitScore,
      dayCount: s.dayCount,
      stopCount: s.stopCount,
      walkingKm: s.walkingKm,
      costPerPerson: s.costPerPerson,
      keptBy: toBrief(findUser(userId)!),
    };
    return { plan, days: s.days };
  }
  return null;
};

export const planHandlers = [
  http.get(api(ENDPOINTS.TRIPS.PLANS(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripOf(user.id, params.tripId as string);
    if (!trip) return notMember();
    return ok((db.plans[trip.id] ?? []).filter(p => !p.deleted));
  }),

  http.get(
    api(ENDPOINTS.TRIPS.PLAN_ITINERARY(':tripId', ':planId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const found = find(
        params.tripId as string,
        user.id,
        params.planId as string
      );
      if (!found)
        return fail(404, 'Phương án không còn khả dụng.', 'PLAN_NOT_FOUND');
      return ok(found);
    }
  ),

  // UC-07-0004: overview, per-member fit (shared scope only), validity.
  http.get(
    api(ENDPOINTS.TRIPS.PLAN_DETAIL(':tripId', ':planId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const tripId = params.tripId as string;
      if (!tripOf(user.id, tripId)) return notMember();
      const found = find(tripId, user.id, params.planId as string);
      if (!found)
        return fail(
          404,
          'Phương án đã bị xóa hoặc không còn khả dụng.',
          'PLAN_NOT_FOUND'
        );
      const detail: PlanDetail = {
        ...found,
        totalCost: found.plan.costPerPerson,
        memberFit: memberFit(tripId, found.plan.id),
        invalidPlaces: found.days
          .flatMap(d => d.stops)
          .filter(s => PLACES.find(p => p.id === s.placeId)?.discontinued)
          .map(s => s.placeName),
      };
      return ok(detail);
    }
  ),

  // UC-07-0001 step 2: what will be used. Only shared fields are listed (NFR-04).
  http.get(api(ENDPOINTS.TRIPS.PLAN_PARAMS(':tripId')), async ({ params }) => {
    const user = me();
    if (!user) return unauthorized();
    const trip = tripOf(user.id, params.tripId as string);
    if (!trip) return notMember();
    const decl = db.myDeclarations[trip.id];
    const others = db.otherDeclarations[trip.id] ?? [];
    const lines: SuggestionParams['lines'] = [];
    if (decl && decl.status !== 'none') {
      (
        [
          'freeDates',
          'budgetPerDay',
          'walking',
          'constraints',
          'places',
        ] as const
      ).forEach(f => {
        const v = fieldValue(decl as Declaration, f);
        if (v)
          lines.push({
            value: v,
            label: {
              freeDates: 'Thời gian rảnh',
              budgetPerDay: 'Ngân sách (của bạn)',
              walking: 'Đi bộ mỗi ngày (của bạn)',
              places: 'Địa điểm đã chọn (của bạn)',
              constraints: 'Giới hạn khác (của bạn)',
            }[f],
          });
      });
    }
    others
      .filter(o => o.sharedSummary)
      .forEach(o =>
        lines.push({
          value: o.sharedSummary!,
          label: `${o.user.fullName} chia sẻ`,
        })
      );
    const result: SuggestionParams = {
      lines,
      dates: tripDates(trip.id),
      members: (db.members[trip.id] ?? []).map(m => ({
        user: m.user,
        status: m.declaration,
      })),
    };
    return ok(result);
  }),

  // UC-07-0001 steps 4-5: a few distinct plans, each checked on the same input.
  http.post(
    api(ENDPOINTS.TRIPS.PLAN_SUGGEST(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();
      const { extra, notifyGroup } = await body<{
        extra?: string;
        notifyGroup?: boolean;
      }>(request);

      // An impossible condition returns an explanation, not a half-built plan.
      if (extra && /(0 ngày|không đi)/i.test(extra)) {
        const none: SuggestionResult = {
          suggestions: [],
          explanation:
            'Không lập được phương án vì điều kiện thêm xung đột với thời gian rảnh của nhóm. Hãy nới điều kiện hoặc cập nhật khai báo.',
        };
        return ok(none);
      }
      const dates = tripDates(trip.id);
      const list: Stored[] = TEMPLATES.map((t, i) => {
        const days = buildDays(t.days, dates, `sg${i}`);
        return {
          days,
          id: id('sg'),
          title: t.title,
          fitScore: t.fit,
          ...summarise(days),
        };
      });
      // Mark the ones this user already kept (UC-07-0002 exception).
      const keptTitles = new Set(
        (db.plans[trip.id] ?? [])
          .filter(p => !p.deleted && p.keptBy.id === user.id)
          .map(p => p.title)
      );
      list.forEach(s => (s.kept = keptTitles.has(s.title)));
      suggestions.set(key(trip.id, user.id), list);

      if (notifyGroup) {
        (db.messages[trip.id] ??= []).push({
          id: id('m'),
          kind: 'event',
          sentAt: new Date().toISOString(),
          text: `${user.fullName} vừa có phương án mới được gợi ý`,
        });
        persist();
      }
      const result: SuggestionResult = {
        suggestions: list.map(s => ({ ...s, days: undefined })),
      };
      return ok(result);
    }
  ),

  // UC-07-0002: keep one suggestion; no duplicates; announces it in the conversation.
  http.post(
    api(ENDPOINTS.TRIPS.PLANS(':tripId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();
      const { name, suggestionId } = await body<{
        name?: string;
        suggestionId: string;
      }>(request);
      const mine = suggestions.get(key(trip.id, user.id)) ?? [];
      const s = mine.find(x => x.id === suggestionId);
      if (!s)
        return fail(
          404,
          'Kết quả gợi ý không còn. Hãy gợi ý lại.',
          'SUGGESTION_GONE'
        );
      const list = (db.plans[trip.id] ??= []);
      if (
        list.some(
          p => !p.deleted && p.keptBy.id === user.id && p.title === s.title
        )
      ) {
        return fail(
          409,
          'Bạn đã giữ phương án này rồi, không tạo bản trùng.',
          'ALREADY_KEPT'
        );
      }
      const label = String.fromCharCode(65 + list.length);
      const plan: KeptPlan = {
        label,
        id: id('plan'),
        fitScore: s.fitScore,
        dayCount: s.dayCount,
        keptBy: toBrief(user),
        stopCount: s.stopCount,
        walkingKm: s.walkingKm,
        title: name?.trim() || s.title,
        costPerPerson: s.costPerPerson,
      };
      list.push(plan);
      db.itineraries[plan.id] = s.days;
      trip.keptPlanCount = list.filter(p => !p.deleted).length;
      s.kept = true;
      // The announcement names the plan only; it never copies the private request (FR-19).
      (db.messages[trip.id] ??= []).push({
        plan,
        id: id('m'),
        kind: 'plan_kept',
        author: toBrief(user),
        sentAt: new Date().toISOString(),
      });
      persist();
      return ok(plan);
    }
  ),

  // UC-07-0003: owner, Phó nhóm or Trưởng nhóm; a finalized plan stays; soft delete.
  http.delete(
    api(ENDPOINTS.TRIPS.PLAN(':tripId', ':planId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (isReadOnly(trip)) return readOnly();
      const plan = db.plans[trip.id]?.find(p => p.id === params.planId);
      if (!plan || plan.deleted)
        return fail(410, 'Phương án đã được xóa trước đó.', 'GONE');
      if (plan.finalized)
        return fail(
          409,
          'Phương án đã được chốt làm lịch trình nên không xóa được.',
          'PLAN_FINALIZED'
        );
      if (plan.keptBy.id !== user.id && trip.myRole === 'member') {
        return fail(
          403,
          'Chỉ chủ phương án, Phó nhóm hoặc Trưởng nhóm xóa được.',
          'FORBIDDEN'
        );
      }
      plan.deleted = true;
      db.messages[trip.id]?.forEach(
        m =>
          m.kind === 'plan_kept' &&
          m.plan.id === plan.id &&
          (m.plan = { ...m.plan, deleted: true })
      );
      trip.keptPlanCount = db.plans[trip.id]!.filter(p => !p.deleted).length;
      if (plan.keptBy.id !== user.id) {
        (db.notifications[plan.keptBy.id] ??= []).unshift({
          id: id('n'),
          read: false,
          kind: 'plan_kept',
          actor: toBrief(user),
          link: `/trips/${trip.id}`,
          createdAt: new Date().toISOString(),
          text: `**${user.fullName}** đã xóa phương án **${plan.label} · ${plan.title}** của bạn`,
        });
      }
      persist();
      return ok(null);
    }
  ),

  // UC-07-0006: only Trưởng nhóm; re-validated; trip moves to chưa bắt đầu / đang diễn ra.
  http.post(
    api(ENDPOINTS.TRIPS.PLAN_FINALIZE(':tripId', ':planId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip) return notMember();
      if (trip.myRole !== 'leader')
        return fail(403, 'Chỉ Trưởng nhóm chốt được phương án.', 'FORBIDDEN');
      if (trip.status !== 'planning') {
        return fail(
          409,
          'Chuyến đi đã được chốt phương án. Lịch trình đang có hiệu lực là phương án đã chốt.',
          'ALREADY_FINAL'
        );
      }
      const plan = db.plans[trip.id]?.find(
        p => p.id === params.planId && !p.deleted
      );
      if (!plan) return fail(410, 'Phương án không còn.', 'GONE');
      const bad = (db.itineraries[plan.id] ?? [])
        .flatMap(d => d.stops)
        .filter(s => PLACES.find(p => p.id === s.placeId)?.discontinued);
      if (bad.length) {
        return fail(
          409,
          `Phương án không còn hợp lệ theo dữ liệu hiện tại: ${bad.map(b => b.placeName).join(', ')} đã ngừng hoạt động. Hãy yêu cầu phương án mới.`,
          'PLAN_INVALID'
        );
      }
      plan.finalized = true;
      const started =
        trip.startDate &&
        trip.startDate <= new Date().toISOString().slice(0, 10);
      trip.status = started ? 'ongoing' : 'not_started';
      (db.messages[trip.id] ??= []).push({
        id: id('m'),
        kind: 'event',
        sentAt: new Date().toISOString(),
        text: `${user.fullName} đã chốt Phương án ${plan.label} · ${plan.title} làm lịch trình của chuyến đi`,
      });
      (db.members[trip.id] ?? [])
        .filter(m => m.user.id !== user.id)
        .forEach(m =>
          (db.notifications[m.user.id] ??= []).unshift({
            id: id('n'),
            read: false,
            kind: 'trip_updated',
            link: `/trips/${trip.id}`,
            createdAt: new Date().toISOString(),
            text: `Trưởng nhóm đã chốt **Phương án ${plan.label}** cho ${trip.name}`,
          })
        );
      persist();
      return ok(trip);
    }
  ),
];
