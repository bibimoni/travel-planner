import type { PlacePriority } from '@/modules/declarations/types';
import type {
  Place,
  PlaceDetail,
  PlaceFilters,
  PlaceSuggestionResult,
} from '@/modules/places/types';

import {
  useQuery,
  useMutation,
  useQueryClient,
  keepPreviousData,
} from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { declarationKeys } from '@/modules/declarations/services/declarations.query';

export const placeKeys = {
  list: (f: PlaceFilters) => ['places', 'list', f] as const,
  detail: (id: string, tripId?: string) =>
    ['places', id, tripId ?? null] as const,
  suggestions: (tripId: string) =>
    ['trips', tripId, 'place-suggestions'] as const,
};

export const placesApi = {
  remove: (tripId: string, placeId: string) =>
    api.delete(ENDPOINTS.TRIPS.MY_PLACE(tripId, placeId)),
  suggestions: (tripId: string) =>
    api.get<PlaceSuggestionResult>(ENDPOINTS.TRIPS.PLACE_SUGGESTIONS(tripId)),
  detail: (id: string, tripId?: string) =>
    api.get<PlaceDetail>(ENDPOINTS.PLACES.DETAIL(id), { params: { tripId } }),
  choose: (tripId: string, placeId: string, priority: PlacePriority) =>
    api.put(ENDPOINTS.TRIPS.MY_PLACE(tripId, placeId), { priority }),
  list: (f: PlaceFilters) =>
    api.get<Place[]>(ENDPOINTS.PLACES.LIST, {
      params: {
        q: f.q || undefined,
        maxDistance: f.maxDistance,
        openNow: f.openNow || undefined,
        categories: f.categories?.length ? f.categories.join(',') : undefined,
      },
    }),
};

export const usePlaces = (filters: PlaceFilters) =>
  useQuery({
    placeholderData: keepPreviousData,
    queryKey: placeKeys.list(filters),
    queryFn: () => placesApi.list(filters),
  });

export const usePlaceDetail = (id: null | string, tripId?: string) =>
  useQuery({
    enabled: !!id,
    queryKey: placeKeys.detail(id ?? '', tripId),
    queryFn: () => placesApi.detail(id!, tripId),
  });

/** Ranked suggestions for the requester only (UC-06-0001). */
export const usePlaceSuggestions = (tripId: string, enabled: boolean) =>
  useQuery({
    enabled,
    retry: false,
    queryKey: placeKeys.suggestions(tripId),
    queryFn: () => placesApi.suggestions(tripId),
  });

const useRefreshChoice = (tripId: string) => {
  const qc = useQueryClient();
  return () => {
    qc.invalidateQueries({ queryKey: declarationKeys.mine(tripId) });
    qc.invalidateQueries({ queryKey: ['places'] });
  };
};

const inline = { skipErrorToast: true };

export const useChoosePlace = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefreshChoice(tripId),
    mutationFn: ({
      placeId,
      priority,
    }: {
      placeId: string;
      priority: PlacePriority;
    }) => placesApi.choose(tripId, placeId, priority),
  });

export const useRemovePlace = (tripId: string) =>
  useMutation({
    meta: inline,
    onSuccess: useRefreshChoice(tripId),
    mutationFn: (placeId: string) => placesApi.remove(tripId, placeId),
  });
