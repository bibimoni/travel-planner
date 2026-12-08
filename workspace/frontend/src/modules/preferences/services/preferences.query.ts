import type { CurrentUser } from '@/modules/auth/types';
import type { TravelPreferences } from '@/modules/preferences/types';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { api } from '@/shared/lib/api';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { writeFlags } from '@/modules/auth/lib/localFlags';
import { authKeys } from '@/modules/auth/services/auth.query';

export const preferencesApi = {
  get: () => api.get<TravelPreferences>(ENDPOINTS.USERS.PREFERENCES),
  save: (prefs: TravelPreferences) =>
    api.put<TravelPreferences>(ENDPOINTS.USERS.PREFERENCES, prefs),
};

export const preferenceKeys = { mine: ['me', 'preferences'] as const };

export const usePreferences = () =>
  useQuery({ queryFn: preferencesApi.get, queryKey: preferenceKeys.mine });

export const useSavePreferences = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: preferencesApi.save,
    onSuccess: prefs => {
      qc.setQueryData(preferenceKeys.mine, prefs);
      // Gin has no onboarding flag yet; remember it per user in this browser.
      qc.setQueryData<CurrentUser>(authKeys.me, u => {
        if (!u) return u;
        writeFlags(u.id, { onboarded: true });
        return { ...u, onboarded: true };
      });
    },
  });
};
