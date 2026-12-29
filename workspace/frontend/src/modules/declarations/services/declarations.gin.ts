import type { WalkingRange } from '@/modules/preferences/types';
import type {
  Declaration,
  ShareableField,
  DeclarationDraftInput,
  TripDeclarationOverview,
} from '@/modules/declarations/types';

import { api } from '@/shared/lib/api';
import { formatDm, formatVnd } from '@/shared/lib/format';
import { assistantApi } from '@/modules/assistant-mock/services/assistant.api';
import {
  WALKING_LABEL,
  CONSTRAINT_OPTIONS,
} from '@/modules/declarations/constants';

/** Gin's yêu cầu cá nhân. It has no walking field, so that goes into the constraints text. */
export type WireDeclaration = {
  userId: string;
  condition: string;
  constraints: string;
  sharedFields: string[];
  budgetMax: null | number;
  confirmedAt: null | string;
  status: 'draft' | 'confirmed';
  requiredPlaceIds: null | string[];
  preferredPlaceIds: null | string[];
  dates: { endDate: string; startDate: string }[];
};

export type WireStatuses = {
  confirmedCount: number;
  myStatus: 'none' | 'draft' | 'confirmed';
  members: {
    userId: string;
    avatarUrl?: string;
    displayName: string;
    /** Only what the caller may read. */
    declaration?: WireDeclaration;
    status: 'none' | 'draft' | 'confirmed';
  }[];
};

const SHARED: Record<ShareableField, string[]> = {
  walking: [],
  freeDates: ['dates'],
  budgetPerDay: ['budget_max'],
  constraints: ['constraints'],
  places: ['required_place_ids', 'preferred_place_ids'],
};
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const WALKING_PREFIX = 'Đi bộ mỗi ngày: ';

const days = (start: string, end: string) => {
  const out: string[] = [];
  const day = new Date(start);
  for (; day <= new Date(end); day.setUTCDate(day.getUTCDate() + 1))
    out.push(day.toISOString().slice(0, 10));
  return out;
};

export const fromWire = (d: WireDeclaration): Declaration => {
  const parts = d.constraints ? d.constraints.split('; ') : [];
  const walking = (Object.keys(WALKING_LABEL) as WalkingRange[]).find(k =>
    parts.includes(WALKING_PREFIX + WALKING_LABEL[k])
  );
  const shared = (key: ShareableField) =>
    SHARED[key].some(f => d.sharedFields?.includes(f));
  return {
    status: d.status,
    note: d.condition,
    walking: walking ?? null,
    budgetPerDay: d.budgetMax,
    confirmedAt: d.confirmedAt,
    freeDates: d.dates.flatMap(r => days(r.startDate, r.endDate)),
    constraints: parts
      .filter(p => !p.startsWith(WALKING_PREFIX))
      .map(p => CONSTRAINT_OPTIONS.find(o => o.label === p)?.value ?? p),
    shared: {
      walking: false,
      places: shared('places'),
      freeDates: shared('freeDates'),
      constraints: shared('constraints'),
      budgetPerDay: shared('budgetPerDay'),
    },
    places: [
      ...(d.requiredPlaceIds ?? []).map(placeId => ({
        placeId,
        name: placeId,
        priority: 'required' as const,
      })),
      ...(d.preferredPlaceIds ?? []).map(placeId => ({
        placeId,
        name: placeId,
        priority: 'preferred' as const,
      })),
    ],
  };
};

const toWire = (input: DeclarationDraftInput) => {
  const placeIds = (priority: 'required' | 'preferred') =>
    input.places
      .filter(p => p.priority === priority && UUID.test(p.placeId))
      .map(p => p.placeId);
  return {
    condition: input.note,
    budgetMax: input.budgetPerDay,
    requiredPlaceIds: placeIds('required'),
    preferredPlaceIds: placeIds('preferred'),
    dates: input.freeDates.map(d => ({ endDate: d, startDate: d })),
    sharedFields: (Object.keys(SHARED) as ShareableField[])
      .filter(k => input.shared[k])
      .flatMap(k => SHARED[k]),
    constraints: [
      ...input.constraints.map(
        v => CONSTRAINT_OPTIONS.find(o => o.value === v)?.label ?? v
      ),
      ...(input.walking ? [WALKING_PREFIX + WALKING_LABEL[input.walking]] : []),
    ].join('; '),
  };
};

/** The fields a member chose to share, as one line; null when there are none. */
const summary = (d: WireDeclaration, placeName: Map<string, string>) => {
  const shares = (field: string) => d.sharedFields?.includes(field);
  const places = (ids: null | string[]) =>
    (ids ?? []).map(id => placeName.get(id) ?? 'một địa điểm').join(', ');
  const day = (r: WireDeclaration['dates'][number]) =>
    r.startDate === r.endDate
      ? formatDm(r.startDate)
      : `${formatDm(r.startDate)}–${formatDm(r.endDate)}`;
  return (
    [
      shares('dates') &&
        d.dates.length > 0 &&
        `rảnh ${d.dates.map(day).join(', ')}`,
      shares('budget_max') &&
        d.budgetMax !== null &&
        d.budgetMax !== undefined &&
        `ngân sách tối đa ${formatVnd(d.budgetMax)}/ngày`,
      shares('constraints') && d.constraints,
      shares('required_place_ids') &&
        places(d.requiredPlaceIds) &&
        `phải đến ${places(d.requiredPlaceIds)}`,
      shares('preferred_place_ids') &&
        places(d.preferredPlaceIds) &&
        `muốn đến ${places(d.preferredPlaceIds)}`,
    ]
      .filter(Boolean)
      .join(' · ') || null
  );
};

const mineUrl = (tripId: string) => `/trips/${tripId}/requirements/me`;

export const ginStatuses = (tripId: string) =>
  api.get<WireStatuses>(`/trips/${tripId}/requirements`);

export const ginDeclarationsApi = {
  mine: async (tripId: string) =>
    fromWire(await api.get<WireDeclaration>(mineUrl(tripId))),
  save: async (
    tripId: string,
    status: 'draft' | 'confirmed',
    input?: Partial<DeclarationDraftInput>
  ) =>
    fromWire(
      await api.put<WireDeclaration>(mineUrl(tripId), {
        ...(input ? toWire(input as DeclarationDraftInput) : {}),
        status,
      })
    ),
  overview: async (tripId: string): Promise<TripDeclarationOverview> => {
    const [statuses, mine] = await Promise.all([
      ginStatuses(tripId),
      api.get<WireDeclaration>(mineUrl(tripId)),
    ]);
    const sharesPlaces = statuses.members.some(m =>
      m.declaration?.sharedFields?.some(f => f.endsWith('_place_ids'))
    );
    // Gin stores only place ids; without the list the line still says there is one.
    const places = sharesPlaces
      ? await assistantApi.mapPlaces().catch(() => [])
      : [];
    const placeName = new Map(places.map(p => [p.id, p.name]));
    return {
      tripDates: [],
      members: statuses.members.map(m => ({
        status: m.status,
        privateSummary: null,
        isMe: m.userId === mine.userId,
        sharedSummary:
          m.status === 'confirmed' && m.declaration
            ? summary(m.declaration, placeName)
            : null,
        user: {
          id: m.userId,
          avatarUrl: m.avatarUrl,
          fullName: m.displayName,
          username: m.displayName,
        },
      })),
    };
  },
};
