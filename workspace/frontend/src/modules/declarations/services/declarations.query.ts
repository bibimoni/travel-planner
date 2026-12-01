import type {
  Declaration,
  DeclarationDraftInput,
  TripDeclarationOverview,
} from '@/modules/declarations/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const declarationsApi = {
  mine: (tripId: string) =>
    api.get<Declaration>(ENDPOINTS.TRIPS.MY_DECLARATION(tripId)),
  overview: (tripId: string) =>
    api.get<TripDeclarationOverview>(ENDPOINTS.TRIPS.DECLARATIONS(tripId)),
  remind: (tripId: string, userId: string) =>
    api.post<null>(ENDPOINTS.TRIPS.REMIND_DECLARATION(tripId, userId)),
  saveDraft: (tripId: string, input: DeclarationDraftInput) =>
    api.put<Declaration>(ENDPOINTS.TRIPS.MY_DECLARATION(tripId), input),
  confirm: (tripId: string, input?: Partial<DeclarationDraftInput>) =>
    api.post<Declaration>(ENDPOINTS.TRIPS.CONFIRM_DECLARATION(tripId), input),
};

export const declarationKeys = {
  overview: (tripId: string) => ['trips', tripId, 'declarations'] as const,
  mine: (tripId: string) => ['trips', tripId, 'declaration', 'me'] as const,
};

export const useMyDeclaration = (tripId: string) =>
  useQuery({
    queryKey: declarationKeys.mine(tripId),
    queryFn: () => declarationsApi.mine(tripId),
  });

export const useDeclarationOverview = (tripId: string) =>
  useQuery({
    queryKey: declarationKeys.overview(tripId),
    queryFn: () => declarationsApi.overview(tripId),
  });

const useRefresh = (tripId: string) => {
  const qc = useQueryClient();
  return (d: Declaration) => {
    qc.setQueryData(declarationKeys.mine(tripId), d);
    qc.invalidateQueries({ queryKey: ['trips', tripId] });
    qc.invalidateQueries({ queryKey: ['trips', 'list'] });
  };
};

export const useSaveDeclarationDraft = (tripId: string) =>
  useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: (input: DeclarationDraftInput) =>
      declarationsApi.saveDraft(tripId, input),
  });

export const useConfirmDeclaration = (tripId: string) =>
  useMutation({
    onSuccess: useRefresh(tripId),
    mutationFn: (input?: Partial<DeclarationDraftInput>) =>
      declarationsApi.confirm(tripId, input),
  });

export const useRemindDeclaration = (tripId: string) =>
  useMutation({
    mutationFn: (userId: string) => declarationsApi.remind(tripId, userId),
  });
