'use client';

import type { SystemRequest } from '../types';
import type { HttpAgent } from '@ag-ui/client';

import { useRef, useState, useEffect } from 'react';

import { useQuery, useQueries } from '@tanstack/react-query';
import { XIcon, LockIcon, SendIcon, SparklesIcon } from 'lucide-react';

import { getAccessToken } from '@/shared/lib/session';
import { Button } from '@/shared/components/ui/button';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { ApiError, refreshSession } from '@/shared/lib/api';

import { PlanCard } from './PlanCard';
import { AskUserForm } from './AskUserForm';
import { RUN_FAILED_MESSAGE } from '../messages';
import { AssistantMarkdown } from './AssistantMarkdown';
import { useKeepAssistantPlan } from './AssistantPlanResults';
import { assistantApi, listAssistantRequests } from '../services/assistant.api';
import {
  runAssistantRequest,
  planIdsFromToolResult,
} from '../services/assistant.runner';

type RunInput = Omit<Parameters<typeof runAssistantRequest>[1], 'accessToken'>;
type ActiveRun = { id?: string; agent?: HttpAgent };
type LiveTurn = { id?: string; text: string; stage: string; answer: string };

function requestText(request: SystemRequest) {
  if (request.body.startsWith('{')) {
    try {
      const body = JSON.parse(request.body);
      if (body && typeof body === 'object' && 'answers' in body)
        return 'Đã trả lời câu hỏi của trợ lý';
    } catch {
      // A user can send text beginning with a brace.
    }
  }
  return request.body;
}

function RequestPlans({
  tripId,
  request,
  readOnly,
}: {
  tripId: string;
  readOnly: boolean;
  request: SystemRequest;
}) {
  const [open, setOpen] = useState(false);
  const ids = [
    ...new Set(
      (request.toolCalls ?? []).flatMap(call =>
        call.toolName === 'suggest_itinerary'
          ? planIdsFromToolResult(call.result)
          : []
      )
    ),
  ];
  const keepPlan = useKeepAssistantPlan(tripId);
  const plans = useQueries({
    queries: ids.map(id => ({
      retry: false,
      enabled: open,
      queryFn: () => assistantApi.getPlan(tripId, id),
      queryKey: ['trips', tripId, 'assistant-plan', id],
    })),
  });
  if (!ids.length) return null;
  return (
    <details
      className='text-sm'
      onToggle={event => setOpen(event.currentTarget.open)}
    >
      <summary className='cursor-pointer font-semibold'>
        Xem {ids.length} phương án
      </summary>
      <div className='mt-2 space-y-2'>
        {plans.map((query, index) =>
          query.data ? (
            <PlanCard
              plan={query.data}
              key={query.data.id}
              onKeep={
                readOnly
                  ? undefined
                  : async name => {
                      await keepPlan(query.data.id, name);
                    }
              }
            />
          ) : (
            <p key={ids[index]} className='text-xs text-muted-foreground'>
              {query.isError
                ? 'Phương án không còn khả dụng.'
                : 'Đang tải phương án…'}
            </p>
          )
        )}
      </div>
    </details>
  );
}

function CancelLink({
  onClick,
  pending,
  disabled,
}: {
  disabled: boolean;
  pending?: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type='button'
      onClick={onClick}
      disabled={disabled}
      className='flex items-center gap-1 text-xs text-muted-foreground underline-offset-2 hover:text-destructive hover:underline disabled:opacity-50'
    >
      <XIcon aria-hidden className='size-3' />
      {pending ? 'Đang hủy…' : 'Hủy yêu cầu'}
    </button>
  );
}

function AssistantBubble({ text }: { text: string }) {
  return (
    <div className='space-y-1'>
      <p className='flex items-center gap-1.5 text-xs font-semibold text-primary'>
        <span className='grid size-6 place-items-center rounded-full bg-primary/10'>
          <SparklesIcon aria-hidden className='size-3.5' />
        </span>
        HarmoTrek AI
      </p>
      <div className='rounded-xl border bg-card px-3 py-2 text-sm'>
        <AssistantMarkdown text={text} />
      </div>
    </div>
  );
}

export function AssistantChatPanel({
  tripId,
  visible,
  readOnly,
}: {
  tripId: string;
  visible: boolean;
  readOnly: boolean;
}) {
  const [draft, setDraft] = useState('');
  const [live, setLive] = useState<null | LiveTurn>(null);
  const [error, setError] = useState('');
  const [cancelling, setCancelling] = useState<string>();
  const active = useRef<null | ActiveRun>(null);
  const end = useRef<HTMLDivElement>(null);
  const history = useQuery({
    enabled: visible,
    queryFn: () => listAssistantRequests(tripId),
    queryKey: ['trips', tripId, 'assistant-requests'],
    refetchInterval: query =>
      query.state.data?.some(request => request.status === 'processing')
        ? 2000
        : false,
  });
  const pendingQuestion = history.data?.findLast(
    request => request.result?.pendingQuestion
  );
  const busy = Boolean(live || cancelling);

  useEffect(
    () => () => {
      const run = active.current;
      active.current = null;
      run?.agent?.abortRun();
    },
    []
  );
  useEffect(() => {
    if (visible) end.current?.scrollIntoView?.({ block: 'nearest' });
  }, [visible, history.data?.length, live?.answer]);

  const start = async (input: RunInput, text: string) => {
    if (active.current || readOnly || cancelling) return;
    const run: ActiveRun = {};
    active.current = run;
    setError('');
    setLive({ text, answer: '', stage: 'Đang gửi yêu cầu…' });
    try {
      await refreshSession();
      if (active.current !== run) return;
      const accessToken = getAccessToken();
      if (!accessToken) throw new ApiError(401, 'Phiên đăng nhập đã hết hạn.');
      const stream = runAssistantRequest(
        tripId,
        { ...input, accessToken },
        {
          onPlan: () => {}, // Gin saves the tool result before closing the stream.
          onError: () => {
            if (active.current === run) setError(RUN_FAILED_MESSAGE);
          },
          onStage: stage => {
            if (active.current === run)
              setLive(turn => turn && { ...turn, stage });
          },
          onAnswer: answer => {
            if (active.current === run)
              setLive(turn => turn && { ...turn, answer });
          },
          onRunStarted: id => {
            if (active.current !== run) return;
            run.id = id;
            if (input.text) setDraft('');
            setLive(turn => turn && { ...turn, id });
          },
        }
      );
      run.agent = stream.agent;
      await stream.finished;
    } catch (reason) {
      if (active.current === run)
        setError(current => current || ApiError.from(reason).message);
    } finally {
      if (active.current === run) {
        await history.refetch();
        if (active.current === run) {
          active.current = null;
          setLive(null);
        }
      }
    }
  };

  const cancel = async (id: string) => {
    if (readOnly || cancelling) return;
    setCancelling(id);
    setError('');
    try {
      await assistantApi.cancel(tripId, id);
      if (active.current?.id === id) {
        const run = active.current;
        active.current = null;
        run.agent?.abortRun();
        setLive(null);
      }
      await history.refetch();
    } catch (reason) {
      setError(ApiError.from(reason).message);
    } finally {
      setCancelling(undefined);
    }
  };

  return (
    <div className='flex h-full min-h-0 flex-col'>
      <p className='flex items-center gap-1.5 border-b px-4 py-2 text-xs text-private'>
        <LockIcon className='size-3.5 shrink-0' />
        <span>
          Đây là cuộc trò chuyện riêng giữa bạn và HarmoTrek AI, nhóm không xem
          được. Tìm hiểu cách chúng tôi xử lý dữ liệu của bạn trong{' '}
          <LegalLink doc='privacy' section='ben-thu-ba' />.
        </span>
      </p>
      <div className='min-h-0 flex-1 space-y-4 overflow-y-auto bg-secondary/40 p-4'>
        {history.isPending ? (
          <p role='status' className='text-sm text-muted-foreground'>
            Đang tải hội thoại…
          </p>
        ) : history.isError ? (
          <FormAlert>
            Chưa tải được hội thoại AI.{' '}
            <button
              className='font-bold underline'
              onClick={() => void history.refetch()}
            >
              Tải lại
            </button>
          </FormAlert>
        ) : (
          !history.data.length &&
          !live && (
            <p className='text-sm text-muted-foreground'>
              Bạn có thể hỏi về chuyến đi hoặc nhờ HarmoTrek AI gợi ý lịch
              trình.
            </p>
          )
        )}
        {history.data
          ?.filter(request => request.id !== live?.id)
          .map(request => (
            <section key={request.id} className='space-y-2'>
              <p className='ml-auto w-fit max-w-[85%] rounded-xl bg-primary px-3 py-2 text-sm whitespace-pre-wrap break-words text-primary-foreground'>
                {requestText(request)}
              </p>
              {request.answer && <AssistantBubble text={request.answer} />}
              <RequestPlans
                tripId={tripId}
                request={request}
                readOnly={readOnly}
              />
              {request.id === pendingQuestion?.id && !readOnly && (
                <AskUserForm
                  disabled={busy}
                  request={request}
                  key={request.result?.pendingQuestion}
                  onSubmit={(toolCallId, answers) =>
                    void start(
                      { answer: { answers, toolCallId } },
                      'Trả lời câu hỏi của trợ lý'
                    )
                  }
                />
              )}
              {(request.status === 'failed' ||
                request.status === 'cancelled') && (
                <div className='space-y-1'>
                  <p className='text-xs text-muted-foreground'>
                    {request.status === 'cancelled'
                      ? 'Đã hủy'
                      : RUN_FAILED_MESSAGE}
                  </p>
                  {!readOnly && (
                    <Button
                      size='xs'
                      disabled={busy}
                      variant='outline'
                      onClick={() =>
                        void start(
                          { retryOf: request.id },
                          requestText(request)
                        )
                      }
                    >
                      Thử lại
                    </Button>
                  )}
                </div>
              )}
              {request.status === 'processing' && !readOnly && (
                <CancelLink
                  disabled={busy}
                  onClick={() => void cancel(request.id)}
                />
              )}
            </section>
          ))}
        {live && (
          <section className='space-y-2'>
            <p className='ml-auto w-fit max-w-[85%] rounded-xl bg-primary px-3 py-2 text-sm whitespace-pre-wrap break-words text-primary-foreground'>
              {live.text}
            </p>
            <p
              role='status'
              className='animate-pulse text-xs text-muted-foreground'
            >
              {live.stage.replace(/…$/, '')}…
            </p>
            {live.answer && <AssistantBubble text={live.answer} />}
            <CancelLink
              pending={Boolean(cancelling)}
              disabled={!live.id || Boolean(cancelling)}
              onClick={() => live.id && void cancel(live.id)}
            />
          </section>
        )}
        {error && <FormAlert>{error}</FormAlert>}
        <div ref={end} />
      </div>
      {readOnly ? (
        <p className='border-t p-3 text-center text-sm text-muted-foreground'>
          Hội thoại chỉ để xem lại.
        </p>
      ) : (
        <form
          className='flex items-end gap-2 border-t p-3'
          onSubmit={event => {
            event.preventDefault();
            const text = draft.trim();
            if (text) void start({ text }, text);
          }}
        >
          <Textarea
            rows={2}
            value={draft}
            disabled={busy}
            aria-label='Hỏi HarmoTrek AI'
            placeholder='Hỏi về chuyến đi…'
            onChange={event => setDraft(event.target.value)}
          />
          <Button
            size='icon'
            type='submit'
            disabled={busy || !draft.trim()}
            aria-label='Gửi cho HarmoTrek AI'
          >
            <SendIcon />
          </Button>
        </form>
      )}
    </div>
  );
}
