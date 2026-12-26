import type { Trip } from '@/modules/trips/types';
import type { ItineraryStop } from '@/modules/plans/types';
import type {
  LiveTrip,
  Adjustment,
  Alternative,
  AdjustmentReason,
  TrackingSettings,
  AlternativesResult,
} from '@/modules/tracking/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api, http } from '@/shared/lib/api';
import { isGinTripId } from '@/modules/trips/tripId';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { useCurrentUser } from '@/modules/auth/services/auth.query';

import {
  toLive,
  markArrived,
  readArrived,
  type WireLive,
  toAlternatives,
  type WireAlternatives,
} from './tracking.gin';

type Report = { note?: string; reason: AdjustmentReason };

export const liveKey = (tripId: string) => ['trips', tripId, 'live'] as const;

export const trackingApi = {
  end: (tripId: string) => api.post<Trip>(ENDPOINTS.TRIPS.END(tripId)),
  settings: () => api.get<TrackingSettings>(ENDPOINTS.USERS.TRACKING_SETTINGS),
  apply: (tripId: string, adjId: string) =>
    api.post(ENDPOINTS.TRIPS.ADJUSTMENT_APPLY(tripId, adjId)),
  saveSettings: (s: TrackingSettings) =>
    api.put<TrackingSettings>(ENDPOINTS.USERS.TRACKING_SETTINGS, s),
  /** Only Gin answers this: the mocks always post. */
  postAgain: (tripId: string, adjId: string) =>
    api.post(ENDPOINTS.TRIPS.ADJUSTMENT_POST(tripId, adjId)),
  /** UC-08-0005: the server builds the iCalendar file. */
  ics: async (tripId: string) =>
    (
      await http.get<string>(ENDPOINTS.TRIPS.ICS(tripId), {
        responseType: 'text',
      })
    ).data,
  arrived: async (tripId: string, userId: string, stopId: string) =>
    isGinTripId(tripId)
      ? markArrived(userId, tripId, stopId)
      : api.post<string[]>(ENDPOINTS.TRIPS.ARRIVALS(tripId), { stopId }),
  propose: (
    tripId: string,
    { alternative, ...report }: Report & { alternative: Alternative }
  ) =>
    api.post<Pick<Adjustment, 'posted'>>(
      ENDPOINTS.TRIPS.ADJUSTMENTS(tripId),
      alternative.choice
        ? { ...alternative.choice, ...report }
        : { alternativeId: alternative.id, ...report }
    ),
  live: async (tripId: string, userId: string): Promise<LiveTrip> => {
    const path = ENDPOINTS.TRIPS.LIVE(tripId);
    if (isGinTripId(tripId))
      return toLive(await api.get<WireLive>(path), readArrived(userId, tripId));
    // Settings belong to the person, so Gin has them for demo trips too.
    const [live, settings] = await Promise.all([
      api.get<LiveTrip>(path),
      trackingApi.settings(),
    ]);
    return { ...live, settings };
  },
  alternatives: async (
    tripId: string,
    {
      stop,
      planId,
      ...report
    }: Report & {
      planId: string;
      /** Without one: the smallest change that fits the members left (UC-08-0003 1.2). */
      stop?: ItineraryStop;
    }
  ) => {
    const path = ENDPOINTS.TRIPS.ADJUSTMENT_ALTERNATIVES(tripId);
    return isGinTripId(tripId)
      ? toAlternatives(
          await api.query<WireAlternatives>(
            path,
            stop
              ? { planId, day: stop.day, seq: stop.order }
              : { planId, refit: true }
          )
        )
      : api.post<AlternativesResult>(path, { stopId: stop?.id, ...report });
  },
};

/** Refreshes every minute so early/late follows the clock (UC-08-0001 step 4). */
export const useLiveTrip = (tripId: string) => {
  const { id } = useCurrentUser();
  return useQuery({
    retry: false,
    // A đề xuất may be waiting right after the last look, so opening /live reads it again.
    staleTime: 0,
    refetchInterval: 60_000,
    queryKey: liveKey(tripId),
    queryFn: () => trackingApi.live(tripId, id),
  });
};

const inline = { skipErrorToast: true };

const useRefresh = (tripId: string) => {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: ['trips', tripId] });
};

export const useSaveTracking = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: trackingApi.saveSettings,
  });

export const useMarkArrived = (tripId: string) => {
  const { id } = useCurrentUser();
  return useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: (stopId: string) => trackingApi.arrived(tripId, id, stopId),
  });
};

export const useAlternatives = (tripId: string) =>
  useMutation({
    meta: inline,
    // A preview saves nothing; a refusal means the lịch trình moved under the dialog.
    onError: useRefresh(tripId),
    mutationFn: (input: Parameters<typeof trackingApi.alternatives>[1]) =>
      trackingApi.alternatives(tripId, input),
  });

// A refusal usually means that someone else changed the lịch trình first, so these read it again either way.
export const useProposeAdjustment = (tripId: string) =>
  useMutation({
    meta: inline,
    onSettled: useRefresh(tripId),
    mutationFn: (input: Parameters<typeof trackingApi.propose>[1]) =>
      trackingApi.propose(tripId, input),
  });

export const usePostAdjustment = (tripId: string) =>
  useMutation({
    meta: inline,
    onSettled: useRefresh(tripId),
    mutationFn: (adjId: string) => trackingApi.postAgain(tripId, adjId),
  });

export const useApplyAdjustment = (tripId: string) =>
  useMutation({
    meta: inline,
    onSettled: useRefresh(tripId),
    mutationFn: (adjId: string) => trackingApi.apply(tripId, adjId),
  });

export const useEndTrip = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    meta: inline,
    mutationFn: () => trackingApi.end(tripId),
    onSettled: () => {
      qc.invalidateQueries({ queryKey: ['trips'] });
      qc.invalidateQueries({ queryKey: ['home'] });
    },
  });
};
