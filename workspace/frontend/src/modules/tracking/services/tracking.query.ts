import type { Trip } from '@/modules/trips/types';
import type {
  LiveTrip,
  Adjustment,
  AdjustmentReason,
  TrackingSettings,
  AlternativesResult,
} from '@/modules/tracking/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api, http } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const liveKey = (tripId: string) => ['trips', tripId, 'live'] as const;

export const trackingApi = {
  end: (tripId: string) => api.post<Trip>(ENDPOINTS.TRIPS.END(tripId)),
  live: (tripId: string) => api.get<LiveTrip>(ENDPOINTS.TRIPS.LIVE(tripId)),
  saveSettings: (s: TrackingSettings) =>
    api.put<TrackingSettings>(ENDPOINTS.USERS.TRACKING_SETTINGS, s),
  arrived: (tripId: string, stopId: string) =>
    api.post<string[]>(ENDPOINTS.TRIPS.ARRIVALS(tripId), { stopId }),
  apply: (tripId: string, adjId: string) =>
    api.post<Adjustment>(ENDPOINTS.TRIPS.ADJUSTMENT_APPLY(tripId, adjId)),
  /** UC-08-0005: the server builds the iCalendar file. */
  ics: async (tripId: string) =>
    (
      await http.get<string>(ENDPOINTS.TRIPS.ICS(tripId), {
        responseType: 'text',
      })
    ).data,
  propose: (
    tripId: string,
    input: { note?: string; alternativeId: string; reason: AdjustmentReason }
  ) => api.post<Adjustment>(ENDPOINTS.TRIPS.ADJUSTMENTS(tripId), input),
  alternatives: (
    tripId: string,
    input: { note?: string; stopId: string; reason: AdjustmentReason }
  ) =>
    api.post<AlternativesResult>(
      ENDPOINTS.TRIPS.ADJUSTMENT_ALTERNATIVES(tripId),
      input
    ),
};

/** Refreshes every minute so early/late follows the clock (UC-08-0001 step 4). */
export const useLiveTrip = (tripId: string) =>
  useQuery({
    retry: false,
    refetchInterval: 60_000,
    queryKey: liveKey(tripId),
    queryFn: () => trackingApi.live(tripId),
  });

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

export const useMarkArrived = (tripId: string) =>
  useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: (stopId: string) => trackingApi.arrived(tripId, stopId),
  });

export const useAlternatives = (tripId: string) =>
  useMutation({
    meta: inline,
    mutationFn: (input: {
      note?: string;
      stopId: string;
      reason: AdjustmentReason;
    }) => trackingApi.alternatives(tripId, input),
  });

export const useProposeAdjustment = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (input: {
      note?: string;
      alternativeId: string;
      reason: AdjustmentReason;
    }) => trackingApi.propose(tripId, input),
  });

export const useApplyAdjustment = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefresh(tripId),
    mutationFn: (adjId: string) => trackingApi.apply(tripId, adjId),
  });

export const useEndTrip = (tripId: string) => {
  const qc = useQueryClient();
  return useMutation({
    meta: inline,
    mutationFn: () => trackingApi.end(tripId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['trips'] });
      qc.invalidateQueries({ queryKey: ['home'] });
    },
  });
};
