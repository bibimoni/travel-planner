import type { Trip } from '@/modules/trips/types';
import type {
  Theme,
  PlaceProposal,
  ProposalInput,
  PublishableTrip,
  ReferenceFilters,
  ReferenceTripCard,
  ReferenceTripDetail,
} from '@/modules/community/types';

import {
  useQuery,
  useMutation,
  useQueryClient,
  keepPreviousData,
  useInfiniteQuery,
} from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

const E = ENDPOINTS.COMMUNITY;

export const communityKeys = {
  proposals: ['community', 'proposals'] as const,
  publishable: ['community', 'publishable'] as const,
  detail: (id: string) => ['community', 'reference-trip', id] as const,
  list: (f: ReferenceFilters) => ['community', 'reference-trips', f] as const,
};

/** Reference trips per page; the next page loads when the list is scrolled to its end. */
export const REFERENCE_PAGE_SIZE = 6;

const listParams = (f: ReferenceFilters) => ({
  q: f.q,
  duration: f.duration,
  location: f.location,
  themes: f.themes?.length ? f.themes.join(',') : undefined,
  places: f.places?.length ? f.places.join(',') : undefined,
});

export const communityApi = {
  remove: (id: string) => api.delete(E.REFERENCE_TRIP(id)),
  use: (id: string) => api.post<Trip>(E.REFERENCE_USE(id)),
  proposals: () => api.get<PlaceProposal[]>(E.MY_PROPOSALS),
  publishable: () => api.get<PublishableTrip[]>(E.PUBLISHABLE),
  proposal: (id: string) => api.get<PlaceProposal>(E.PROPOSAL(id)),
  detail: (id: string) => api.get<ReferenceTripDetail>(E.REFERENCE_TRIP(id)),
  propose: (input: ProposalInput) =>
    api.post<PlaceProposal>(E.PROPOSALS, input),
  resubmit: (id: string, input: ProposalInput) =>
    api.put<PlaceProposal>(E.PROPOSAL(id), input),
  proposalPage: (status: string | undefined, page: number) =>
    api.getPage<PlaceProposal>(E.MY_PROPOSALS, {
      params: { page, status, pageSize: 10 },
    }),
  publish: (input: {
    title: string;
    tripId: string;
    themes: Theme[];
    description?: string;
  }) => api.post<ReferenceTripCard>(E.REFERENCE_TRIPS, input),
  page: (f: ReferenceFilters, page: number) =>
    api.getPage<ReferenceTripCard>(E.REFERENCE_TRIPS, {
      params: { ...listParams(f), page, pageSize: REFERENCE_PAGE_SIZE },
    }),
  list: (f: ReferenceFilters) =>
    api.get<ReferenceTripCard[]>(E.REFERENCE_TRIPS, {
      params: {
        q: f.q,
        duration: f.duration,
        location: f.location,
        themes: f.themes?.length ? f.themes.join(',') : undefined,
        places: f.places?.length ? f.places.join(',') : undefined,
      },
    }),
};

export const useInfiniteReferences = (f: ReferenceFilters) =>
  useInfiniteQuery({
    initialPageParam: 1,
    placeholderData: keepPreviousData,
    queryKey: [...communityKeys.list(f), 'pages'],
    queryFn: ({ pageParam }) => communityApi.page(f, pageParam),
    getNextPageParam: last =>
      last.meta.page < last.meta.totalPage ? last.meta.page + 1 : undefined,
  });

export const useReferenceList = (f: ReferenceFilters) =>
  useQuery({
    placeholderData: prev => prev,
    queryKey: communityKeys.list(f),
    queryFn: () => communityApi.list(f),
  });

export const useReferenceDetail = (id: string) =>
  useQuery({
    retry: false,
    queryKey: communityKeys.detail(id),
    queryFn: () => communityApi.detail(id),
  });

export const usePublishable = () =>
  useQuery({
    queryFn: communityApi.publishable,
    queryKey: communityKeys.publishable,
  });

export const useProposalPages = (status?: string) =>
  useInfiniteQuery({
    initialPageParam: 1,
    placeholderData: keepPreviousData,
    queryKey: [...communityKeys.proposals, 'pages', status ?? 'all'],
    queryFn: ({ pageParam }) => communityApi.proposalPage(status, pageParam),
    getNextPageParam: last =>
      last.meta.page < last.meta.totalPage ? last.meta.page + 1 : undefined,
  });

export const useProposal = (id: string) =>
  useQuery({
    retry: false,
    queryFn: () => communityApi.proposal(id),
    queryKey: [...communityKeys.proposals, id],
  });

export const useMyProposals = () =>
  useQuery({
    queryFn: communityApi.proposals,
    queryKey: communityKeys.proposals,
  });

const inline = { skipErrorToast: true };

const useInvalidateCommunity = () => {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: ['community'] });
};

export const usePublishReference = () =>
  useMutation({
    meta: inline,
    mutationFn: communityApi.publish,
    onSuccess: useInvalidateCommunity(),
  });

export const useRemoveReference = () =>
  useMutation({
    meta: inline,
    mutationFn: communityApi.remove,
    onSuccess: useInvalidateCommunity(),
  });

export const useUseReference = () => {
  const qc = useQueryClient();
  return useMutation({
    meta: inline,
    mutationFn: communityApi.use,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['trips'] }),
  });
};

export const useSubmitProposal = () =>
  useMutation({
    meta: inline,
    onSuccess: useInvalidateCommunity(),
    mutationFn: ({ id, input }: { id?: string; input: ProposalInput }) =>
      id ? communityApi.resubmit(id, input) : communityApi.propose(input),
  });
