import type { Plan, SuggestPlanInput } from '../types';

import { toast } from 'sonner';
import { useMutation } from '@tanstack/react-query';

import { ApiError } from '@/shared/lib/api';

import { assistantApi } from '../services/assistant.api';

/**
 * "Gợi ý phương án" by the solver (UC-07-0001). It belongs to the workspace, not
 * to the dialog, so closing the dialog does not lose the answer.
 */
export const useSuggestPlans = (
  tripId: string,
  {
    onError,
    onResult,
  }: {
    onResult: (plans: Plan[]) => void;
    onError: (error: ApiError) => void;
  }
) =>
  useMutation({
    meta: { skipErrorToast: true },
    onError: reason => onError(ApiError.from(reason)),
    mutationFn: (input: SuggestPlanInput) =>
      assistantApi.suggest(tripId, input),
    onSuccess: answer => {
      const { found = 1, requested = found } = answer;
      if (found < requested)
        toast.info(`Chỉ lập được ${found}/${requested} phương án khác nhau.`);
      onResult(answer.plans ?? [answer]);
    },
  });
