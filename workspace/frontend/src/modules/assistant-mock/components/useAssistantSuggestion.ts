'use client';

import type { HttpAgent } from '@ag-ui/client';
import type { Plan, SystemRequest, AssistantSuggestions } from '../types';

import { useRef, useState, useEffect } from 'react';

import { getAccessToken } from '@/shared/lib/session';
import { ApiError, refreshSession } from '@/shared/lib/api';

import { RUN_FAILED_MESSAGE } from '../messages';
import { assistantApi, findAssistantRequest } from '../services/assistant.api';
import {
  runAssistantRequest,
  planIdsFromToolResult,
} from '../services/assistant.runner';

type RunInput = Pick<
  Parameters<typeof runAssistantRequest>[1],
  'text' | 'answer' | 'retryOf'
>;
type ActiveRun = { id?: string; agent?: HttpAgent };

const message = (reason: unknown) => ApiError.from(reason).message;

export type AssistantSuggestion = ReturnType<typeof useAssistantSuggestion>;

/**
 * One "Gợi ý phương án" run. It lives in the workspace, not in the dialog, so
 * the user can close the dialog while the assistant works.
 */
export function useAssistantSuggestion(
  tripId: string,
  handlers: {
    onQuestion?: () => void;
    onResult: (result: AssistantSuggestions) => void;
  }
) {
  // The run outlives renders, so it must call the latest handlers.
  const callbacks = useRef(handlers);
  useEffect(() => {
    callbacks.current = handlers;
  });
  const [extra, setExtra] = useState('');
  const [answer, setAnswer] = useState('');
  const [stage, setStage] = useState('');
  const [failure, setFailure] = useState('');
  const [request, setRequest] = useState<SystemRequest>();
  const [retryId, setRetryId] = useState<string>();
  const [requestId, setRequestId] = useState<string>();
  const [cancelling, setCancelling] = useState(false);
  const active = useRef<null | ActiveRun>(null);
  const collected = useRef(new Map<string, Plan>());

  const [planCount, setPlanCount] = useState(1);

  const reset = () => {
    setStage('');
    setAnswer('');
    setFailure('');
    setRequest(undefined);
    setRetryId(undefined);
    setRequestId(undefined);
    collected.current.clear();
  };

  // Leaving the workspace (or switching trips) drops the run with it.
  useEffect(
    () => () => {
      const run = active.current;
      active.current = null;
      run?.agent?.abortRun();
      reset();
      setExtra('');
    },
    [tripId]
  );

  const start = async (input: RunInput) => {
    if (active.current) return;
    const run: ActiveRun = {};
    active.current = run;
    const planIds = new Set<string>();
    let streamedAnswer = '';
    let streamError = '';
    setFailure('');
    setRetryId(undefined);
    setRequestId(undefined);
    setStage('Đang gửi yêu cầu…');
    try {
      // The SSE transport does not use the shared client's 401 interceptor.
      await refreshSession();
      if (active.current !== run) return;
      const accessToken = getAccessToken();
      if (!accessToken) throw new ApiError(401, 'Phiên đăng nhập đã hết hạn.');

      const stream = runAssistantRequest(
        tripId,
        { ...input, accessToken },
        {
          onPlan: id => {
            planIds.add(id);
          },
          onError: error => {
            streamError = error;
          },
          onStage: status => {
            if (active.current === run) setStage(status);
          },
          onAnswer: text => {
            streamedAnswer = text;
            if (active.current === run) setAnswer(text);
          },
          onRunStarted: id => {
            if (active.current !== run) return;
            run.id = id;
            setRequestId(id);
            setAnswer('');
            setRequest(undefined);
          },
        }
      );
      run.agent = stream.agent;
      await stream.finished.catch(reason => {
        streamError ||= message(reason);
      });
      if (active.current !== run) return;
      if (!run.id) {
        setFailure(
          streamError || 'Trợ lý chưa bắt đầu xử lý. Bạn có thể thử lại.'
        );
        setRetryId(input.retryOf);
        return;
      }

      setStage('Đang tải kết quả…');
      setRequestId(undefined);
      const stored = await findAssistantRequest(tripId, run.id);
      if (active.current !== run) return;
      const finalAnswer = stored?.answer || streamedAnswer;
      setAnswer(finalAnswer);
      setRequest(stored);
      if (stored?.status === 'failed' || stored?.status === 'cancelled') {
        setRetryId(stored.id);
        setFailure(
          stored.status === 'cancelled' ? 'Yêu cầu đã hủy.' : RUN_FAILED_MESSAGE
        );
        return;
      }
      if (streamError && stored?.status !== 'completed') {
        setFailure(RUN_FAILED_MESSAGE);
        return;
      }

      for (const call of stored?.toolCalls ?? []) {
        if (call.toolName === 'suggest_itinerary') {
          for (const id of planIdsFromToolResult(call.result)) planIds.add(id);
        }
      }
      const plans = await Promise.all(
        [...planIds]
          .filter(id => !collected.current.has(id))
          .map(id => assistantApi.getPlan(tripId, id))
      );
      if (active.current !== run) return;
      for (const plan of plans) collected.current.set(plan.id, plan);
      setExtra('');
      if (stored?.result?.pendingQuestion) callbacks.current.onQuestion?.();
      if (collected.current.size && !stored?.result?.pendingQuestion) {
        const plans = [...collected.current.values()];
        reset();
        callbacks.current.onResult({ plans, answer: finalAnswer });
      } else if (!finalAnswer && !stored?.result?.pendingQuestion) {
        setFailure(
          'Trợ lý chưa trả về phương án. Bạn có thể bổ sung yêu cầu và thử lại.'
        );
      }
    } catch (reason) {
      if (active.current === run) setFailure(message(reason));
    } finally {
      if (active.current === run) {
        active.current = null;
        setRequestId(undefined);
        setStage('');
      }
    }
  };

  const cancel = async () => {
    const run = active.current;
    if (!run?.id || cancelling) return;
    setCancelling(true);
    try {
      await assistantApi.cancel(tripId, run.id);
      if (active.current !== run) return;
      active.current = null;
      run.agent?.abortRun();
      setRequestId(undefined);
      setRetryId(run.id);
      setStage('');
      setFailure('Yêu cầu đã hủy.');
    } catch (reason) {
      if (active.current === run) setFailure(message(reason));
    } finally {
      setCancelling(false);
    }
  };

  const busy = Boolean(stage);
  const pendingQuestion = request?.result?.pendingQuestion;
  return {
    busy,
    extra,
    reset,
    stage,
    start,
    answer,
    cancel,
    failure,
    request,
    retryId,
    setExtra,
    planCount,
    requestId,
    cancelling,
    setPlanCount,
    pendingQuestion,
    /** Something is waiting for the user in the dialog. */
    attention: !busy && Boolean(pendingQuestion || failure || answer),
  };
}
