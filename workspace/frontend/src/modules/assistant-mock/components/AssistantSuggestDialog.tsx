'use client';

import type { HttpAgent } from '@ag-ui/client';
import type { Plan, SystemRequest, AssistantSuggestions } from '../types';

import { useRef, useState, useEffect } from 'react';

import { useQuery } from '@tanstack/react-query';
import { LockIcon, Loader2Icon } from 'lucide-react';

import { Label } from '@/shared/components/ui/label';
import { getAccessToken } from '@/shared/lib/session';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { useMe } from '@/modules/auth/services/auth.query';
import { ApiError, refreshSession } from '@/shared/lib/api';
import { useTripMembers } from '@/modules/trips/services/trips.query';
import {
  fromWire,
  ginStatuses,
} from '@/modules/declarations/services/declarations.gin';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { AskUserForm } from './AskUserForm';
import { RUN_FAILED_MESSAGE } from '../messages';
import { AssistantMarkdown } from './AssistantMarkdown';
import { CurrentPlanParameters } from './CurrentPlanParameters';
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
const defaultPrompt =
  'Gợi ý phương án lịch trình cho chuyến đi này dựa trên các khai báo đã xác nhận.';

export function AssistantSuggestDialog({
  tripId,
  onClose,
  onResult,
}: {
  tripId: string;
  onClose: () => void;
  onResult: (result: AssistantSuggestions) => void;
}) {
  const members = useTripMembers(tripId);
  const statuses = useQuery({
    queryFn: () => ginStatuses(tripId),
    queryKey: ['trips', tripId, 'declaration-statuses'],
  });
  const me = useMe();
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

  const params = useQuery({
    queryKey: ['trips', tripId, 'plan-parameters'],
    queryFn: () => assistantApi.planParameters(tripId),
  });

  useEffect(
    () => () => {
      const run = active.current;
      active.current = null;
      run?.agent?.abortRun();
    },
    []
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
      if (collected.current.size && !stored?.result?.pendingQuestion) {
        onResult({
          answer: finalAnswer,
          plans: [...collected.current.values()],
        });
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

  const pendingQuestion = request?.result?.pendingQuestion;
  const busy = Boolean(stage);
  return (
    <Dialog open onOpenChange={open => !open && !busy && onClose()}>
      <DialogContent
        showCloseButton={!busy}
        className='max-h-[92dvh] overflow-y-auto sm:max-w-xl'
      >
        <DialogHeader>
          <DialogTitle>Gợi ý phương án</DialogTitle>
          <DialogDescription className='flex items-center gap-1.5'>
            <LockIcon className='size-3.5' /> Yêu cầu riêng tư. Phương án bạn
            giữ sẽ hiện với cả nhóm.
          </DialogDescription>
        </DialogHeader>

        {params.data && !busy && !answer && !pendingQuestion && (
          <CurrentPlanParameters
            viewerId={me.data?.id}
            parameters={params.data}
            avatars={Object.fromEntries(
              (members.data ?? []).map(m => [
                m.user.id,
                m.user.avatarUrl ?? undefined,
              ])
            )}
            declarations={
              statuses.data &&
              Object.fromEntries(
                statuses.data.members.map(m => [
                  m.userId,
                  m.declaration && fromWire(m.declaration),
                ])
              )
            }
          />
        )}
        {busy && (
          <p
            role='status'
            className='flex items-center gap-2 text-sm font-semibold'
          >
            <Loader2Icon className='size-4 animate-spin text-primary' />
            {stage}
          </p>
        )}
        {answer && (
          <div className='text-sm'>
            <AssistantMarkdown text={answer} />
          </div>
        )}
        {failure && <FormAlert>{failure}</FormAlert>}
        {request && pendingQuestion && (
          <AskUserForm
            disabled={busy}
            request={request}
            key={pendingQuestion}
            onSubmit={(toolCallId, answers) =>
              void start({ answer: { answers, toolCallId } })
            }
          />
        )}
        {!busy && !pendingQuestion && (
          <div className='space-y-1.5'>
            <Label htmlFor='suggest-extra'>
              Thêm điều kiện cho lần này (không bắt buộc)
            </Label>
            <Textarea
              rows={3}
              value={extra}
              id='suggest-extra'
              onChange={event => setExtra(event.target.value)}
              placeholder='Ví dụ: đi 2 ngày quanh Hồ Gươm, ngân sách 1,5 triệu'
            />
          </div>
        )}
        <DialogFooter>
          {busy ? (
            <Button
              onClick={cancel}
              variant='outline'
              disabled={!requestId || cancelling}
            >
              {cancelling ? 'Đang hủy…' : 'Hủy yêu cầu'}
            </Button>
          ) : (
            <>
              <Button variant='outline' onClick={onClose}>
                Đóng
              </Button>
              {retryId && (
                <Button
                  variant='outline'
                  onClick={() => void start({ retryOf: retryId })}
                >
                  Thử lại
                </Button>
              )}
              {!pendingQuestion && (
                <Button
                  onClick={() =>
                    void start({
                      text: extra.trim()
                        ? `${defaultPrompt}\n${extra.trim()}`
                        : defaultPrompt,
                    })
                  }
                >
                  {answer ? 'Gửi tiếp' : 'Gợi ý phương án'}
                </Button>
              )}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
