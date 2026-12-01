import type { Declaration, PlacePriority } from '@/modules/declarations/types';
import type {
  PlaceFilters,
  PlaceCategory,
  PlaceSuggestionResult,
} from '@/modules/places/types';

import { http } from 'msw';

import { ENDPOINTS } from '@/shared/constants/endpoints';

import { db, persist, findUser } from '../db';
import { PLACES, CATALOGUE_SOURCE } from '../fixtures/places';
import { ok, api, body, fail, session, unauthorized } from '../http';

const me = () => findUser(session.userId());
const fold = (v: string) =>
  v.normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/g, 'd').toLowerCase();

const tripOf = (userId: string, tripId: string) =>
  db.trips.find(t => t.id === tripId && db.membership[userId]?.includes(t.id));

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
    freeDates: false,
    constraints: false,
    budgetPerDay: false,
  },
});

/** Fit with the group and the reasons, from preferences + declared limits (mock ranking). */
export const rankPlace = (
  userId: string,
  tripId: string | undefined,
  placeId: string
) => {
  const place = PLACES.find(p => p.id === placeId)!;
  const prefs = db.preferences[userId];
  const decl = tripId ? db.myDeclarations[tripId] : undefined;
  let score = 55;
  const reasons: string[] = [];

  const likes: Record<string, string[]> = {
    cafe: ['egg_coffee'],
    food: ['pho', 'bun_cha', 'street_food'],
    heritage: ['temples', 'french_architecture'],
    checkin: ['unique_checkin', 'old_quarter_walk'],
    arts: ['traditional_arts', 'french_architecture'],
  };
  const liked = [...(prefs?.places ?? []), ...(prefs?.foods ?? [])].filter(v =>
    likes[place.category]?.includes(v)
  );
  if (liked.length) {
    score += 18;
    reasons.push('Khớp sở thích bạn đã chọn');
  }
  if (place.openNow) {
    score += 6;
    reasons.push(place.openLabel);
  }
  if (place.distanceM <= 700) {
    score += 6;
    reasons.push(`Gần, khoảng ${place.distanceM} m`);
  }
  if (decl?.walking === 'under_1km' && place.distanceM > 900) {
    score -= 15;
    reasons.push('Hơi xa so với giới hạn đi bộ của bạn');
  }
  if (
    decl?.constraints.includes('avoid_crowds') &&
    place.note?.includes('Đông')
  ) {
    score -= 10;
    reasons.push('Có giờ đông, nên tránh khung đó');
  }
  if (decl?.budgetPerDay && place.cost > decl.budgetPerDay / 4) score -= 6;
  if (decl?.places.some(x => x.placeId === place.id)) {
    score += 8;
    reasons.push('Bạn đã chọn địa điểm này cho chuyến đi');
  }
  if (!place.verified) score -= 4;
  return {
    place,
    fitScore: Math.max(20, Math.min(98, score)),
    reasons: reasons.length ? reasons : ['Địa điểm nổi bật khu Hồ Gươm'],
  };
};

export const placeHandlers = [
  // Browse + filter (frames exp, exp-open). No trip needed.
  http.get(api(ENDPOINTS.PLACES.LIST), async ({ request }) => {
    if (!session.userId()) return unauthorized();
    const u = new URL(request.url).searchParams;
    const filters: PlaceFilters = {
      q: u.get('q') ?? undefined,
      openNow: u.get('open_now') === 'true',
      maxDistance: u.get('max_distance')
        ? Number(u.get('max_distance'))
        : undefined,
      categories: u.get('categories')?.split(',').filter(Boolean) as
        | undefined
        | PlaceCategory[],
    };
    const q = fold(filters.q ?? '');
    const list = PLACES.filter(
      p =>
        (!q || fold(p.name).includes(q) || fold(p.address).includes(q)) &&
        (!filters.openNow || p.openNow) &&
        (!filters.maxDistance || p.distanceM <= filters.maxDistance) &&
        (!filters.categories?.length || filters.categories.includes(p.category))
    ).sort((a, b) => a.distanceM - b.distanceM);
    // Paged like every Gin list endpoint: ?page&page_size → meta.
    const page = Math.max(1, Number(u.get('page') ?? 1));
    const pageSize = Math.min(50, Number(u.get('page_size') ?? 20));
    const totalPage = Math.max(1, Math.ceil(list.length / pageSize));
    return ok(list.slice((page - 1) * pageSize, page * pageSize), {
      page,
      pageSize,
      totalPage,
      total: list.length,
    });
  }),

  // UC-06-0002. With ?trip_id the member also sees fit and their own choice.
  http.get(api(ENDPOINTS.PLACES.DETAIL(':id')), async ({ params, request }) => {
    const user = me();
    if (!user) return unauthorized();
    const place = PLACES.find(p => p.id === params.id);
    if (!place) return fail(404, 'Không tìm thấy địa điểm.', 'PLACE_NOT_FOUND');
    const tripId =
      new URL(request.url).searchParams.get('trip_id') ?? undefined;
    const trip = tripId ? tripOf(user.id, tripId) : undefined;
    return ok({
      ...place,
      inTrip: trip
        ? {
            fitScore: rankPlace(user.id, trip.id, place.id).fitScore,
            myChoice:
              db.myDeclarations[trip.id]?.places.find(
                x => x.placeId === place.id
              )?.priority ?? null,
          }
        : null,
    });
  }),

  // UC-06-0001: ranked for the requester only, with reason and data source.
  http.get(
    api(ENDPOINTS.TRIPS.PLACE_SUGGESTIONS(':tripId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip)
        return fail(403, 'Bạn không còn trong chuyến đi này.', 'NOT_A_MEMBER');
      const declared = db.myDeclarations[trip.id]?.status;
      // Nothing to rank by: ask for a declaration first.
      if (!db.preferences[user.id] && (!declared || declared === 'none')) {
        return fail(
          422,
          'Chưa có sở thích hay yêu cầu cá nhân để gợi ý. Hãy khai báo trước.',
          'NEED_INPUT'
        );
      }
      const items = PLACES.filter(p => !p.discontinued)
        .map(p => rankPlace(user.id, trip.id, p.id))
        .sort((a, b) => b.fitScore - a.fitScore)
        .slice(0, 8);
      const result: PlaceSuggestionResult = {
        items,
        source: CATALOGUE_SOURCE,
        generatedAt: new Date().toISOString(),
        basis: (db.members[trip.id]?.length ?? 1) > 1 ? 'group' : 'personal',
      };
      return ok(result);
    }
  ),

  // UC-06-0003: add or change a place in my declaration; the sharing level stays.
  http.put(
    api(ENDPOINTS.TRIPS.MY_PLACE(':tripId', ':placeId')),
    async ({ params, request }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip)
        return fail(403, 'Bạn không còn trong chuyến đi này.', 'NOT_A_MEMBER');
      if (trip.archived || trip.status === 'ended') {
        return fail(
          409,
          'Chuyến đi đã kết thúc nên không chọn thêm địa điểm được.',
          'READ_ONLY'
        );
      }
      const place = PLACES.find(p => p.id === params.placeId);
      if (!place)
        return fail(404, 'Không tìm thấy địa điểm.', 'PLACE_NOT_FOUND');
      if (place.discontinued) {
        return fail(
          409,
          'Địa điểm không còn khả dụng nên không thêm được. Lựa chọn hiện có của bạn được giữ nguyên.',
          'PLACE_UNAVAILABLE'
        );
      }
      const { priority } = await body<{ priority: PlacePriority }>(request);
      const decl = (db.myDeclarations[trip.id] ??= emptyDeclaration());
      const existing = decl.places.find(x => x.placeId === place.id);
      if (existing) existing.priority = priority;
      else decl.places.push({ priority, name: place.name, placeId: place.id });
      persist();
      return ok(decl);
    }
  ),

  // UC-06-0004: remove from my declaration; applies to the next planning run only.
  http.delete(
    api(ENDPOINTS.TRIPS.MY_PLACE(':tripId', ':placeId')),
    async ({ params }) => {
      const user = me();
      if (!user) return unauthorized();
      const trip = tripOf(user.id, params.tripId as string);
      if (!trip)
        return fail(403, 'Bạn không còn trong chuyến đi này.', 'NOT_A_MEMBER');
      if (trip.archived || trip.status === 'ended')
        return fail(409, 'Chuyến đi đã kết thúc.', 'READ_ONLY');
      const decl = db.myDeclarations[trip.id];
      if (!decl?.places.some(x => x.placeId === params.placeId)) {
        return fail(410, 'Địa điểm này đã được bỏ từ một phiên khác.', 'GONE');
      }
      decl.places = decl.places.filter(x => x.placeId !== params.placeId);
      persist();
      return ok(decl);
    }
  ),
];
