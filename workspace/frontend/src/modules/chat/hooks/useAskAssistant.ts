'use client';

import { useState } from 'react';

import { refreshSession } from '@/shared/lib/api';
import { getAccessToken } from '@/shared/lib/session';
import { runAssistantRequest } from '@/modules/assistant-mock/services/assistant.runner';

export const AI_MENTION = '@HarmoTrek AI';

/** Public question (UC-05-0007): the server posts the answer into the group chat. */
export function useAskAssistant(tripId: string) {
  const [asking, setAsking] = useState(false);
  const [error, setError] = useState<null | string>(null);

  const ask = async (question: string) => {
    setAsking(true);
    setError(null);
    const failed = () =>
      setError('HarmoTrek AI chưa trả lời được, hãy thử lại.');
    try {
      await refreshSession();
      const accessToken = getAccessToken();
      if (!accessToken) return failed();
      await runAssistantRequest(
        tripId,
        { accessToken, public: true, text: question },
        {
          onError: failed,
          onPlan: () => {},
          onStage: () => {},
          onAnswer: () => {},
          onRunStarted: () => {},
        }
      ).finished;
    } catch {
      failed();
    } finally {
      setAsking(false);
    }
  };

  return { ask, error, asking };
}
