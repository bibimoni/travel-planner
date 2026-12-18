'use client';

import type { HttpAgent } from '@ag-ui/client';
import type {
  Plan,
  RequestStatus,
  SystemRequest,
  PlanParameters,
} from '../types';

import { useRef, useState, useCallback } from 'react';

import { formatVnd } from '@/shared/lib/format';
import { Input } from '@/shared/components/ui/input';
import { Label } from '@/shared/components/ui/label';
import { getAccessToken } from '@/shared/lib/session';
import { Button } from '@/shared/components/ui/button';
import { Textarea } from '@/shared/components/ui/textarea';
import { ApiError, refreshSession } from '@/shared/lib/api';

import { PlanCard } from './PlanCard';
import { AskUserForm } from './AskUserForm';
import { assistantApi } from '../services/assistant.api';
import { CurrentPlanParameters } from './CurrentPlanParameters';
import { runAssistantRequest } from '../services/assistant.runner';

const STATUS_LABELS: Record<RequestStatus, string> = {
  failed: 'Lỗi',
  cancelled: 'Đã hủy',
  completed: 'Hoàn tất',
  processing: 'Đang xử lý',
};

type ActiveRequest = {
  id?: string;
  body: string;
  stage: string;
  answer: string;
};

const errorMessage = (error: unknown) => {
  const apiError = ApiError.from(error);
  if (apiError.status === 401)
    return 'Phiên đăng nhập hết hạn hoặc token không hợp lệ: đăng nhập lại rồi bấm "Mở chuyến đi", hoặc dán access token mới.';
  if (apiError.status !== -1) return apiError.message;
  return error instanceof Error ? error.message : 'Đã có lỗi xảy ra.';
};

export function AssistantMockPage({
  initialTripId = '',
}: {
  initialTripId?: string;
}) {
  const [tripInput, setTripInput] = useState(initialTripId);
  const [tripId, setTripId] = useState(initialTripId);
  const [tokenInput, setTokenInput] = useState('');
  const [accessToken, setAccessToken] = useState('');
  // True when the page borrows the app's signed-in session instead of a pasted token.
  const [useSession, setUseSession] = useState(false);
  const [requests, setRequests] = useState<SystemRequest[]>([]);
  const [keptPlans, setKeptPlans] = useState<Plan[]>([]);
  const [parameters, setParameters] = useState<null | PlanParameters>(null);
  const [suggestions, setSuggestions] = useState<Plan[]>([]);
  const [active, setActive] = useState<null | ActiveRequest>(null);
  const [draft, setDraft] = useState('');
  const [days, setDays] = useState(2);
  const [budgetVnd, setBudgetVnd] = useState(1_500_000);
  const [startDate, setStartDate] = useState('');
  const [loading, setLoading] = useState(false);
  const [suggesting, setSuggesting] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const [error, setError] = useState('');
  const agentRef = useRef<null | HttpAgent>(null);
  const cancelRequested = useRef(false);

  const refreshRequests = useCallback(async (id: string, token: string) => {
    const result = await assistantApi.requests(id, token);
    setRequests(result.requests);
  }, []);

  const refreshKeptPlans = useCallback(async (id: string, token: string) => {
    const result = await assistantApi.keptPlans(id, token);
    setKeptPlans(result.plans);
  }, []);

  const refreshParameters = useCallback(async (id: string, token: string) => {
    setParameters(await assistantApi.planParameters(id, token));
  }, []);

  // Only the latest load may report: an older trip's answer must not clear a newer one's state.
  const loadSeq = useRef(0);
  const load = useCallback(
    (id: string, token: string) => {
      const seq = ++loadSeq.current;
      setLoading(true);
      setError('');
      void Promise.all([
        refreshRequests(id, token),
        refreshKeptPlans(id, token),
        refreshParameters(id, token),
      ])
        .catch(reason => {
          if (seq === loadSeq.current) setError(errorMessage(reason));
        })
        .finally(() => {
          if (seq === loadSeq.current) setLoading(false);
        });
    },
    [refreshKeptPlans, refreshParameters, refreshRequests]
  );

  const addSuggestion = useCallback((plan: Plan) => {
    setSuggestions(current => [
      plan,
      ...current.filter(item => item.id !== plan.id),
    ]);
  }, []);

  const startRun = (options: {
    body: string;
    text?: string;
    retryOf?: string;
    answer?: {
      toolCallId: string;
      answers: Record<string, number | string | boolean | string[]>;
    };
  }) => {
    if (!tripId || !accessToken || active) return;
    setError('');
    cancelRequested.current = false;
    setActive({ answer: '', body: options.body, stage: 'Đang khởi tạo' });
    // The SSE stream bypasses the API client's 401 refresh, so renew first.
    void (
      useSession
        ? refreshSession().then(() => getAccessToken() ?? accessToken)
        : Promise.resolve(accessToken)
    ).then(
      token => {
        setAccessToken(token);
        streamRun(options, token);
      },
      reason => {
        setActive(null);
        setError(errorMessage(reason));
      }
    );
  };

  const streamRun = (
    options: Parameters<typeof startRun>[0],
    accessToken: string
  ) => {
    const run = runAssistantRequest(
      tripId,
      {
        accessToken,
        text: options.text,
        answer: options.answer,
        retryOf: options.retryOf,
      },
      {
        onError: message => {
          if (!cancelRequested.current) setError(message);
        },
        onRunStarted: id => {
          setActive(current => (current ? { ...current, id } : current));
        },
        onStage: stage => {
          setActive(current => (current ? { ...current, stage } : current));
        },
        onAnswer: answer => {
          setActive(current => (current ? { ...current, answer } : current));
        },
        onPlan: planId => {
          void assistantApi
            .getPlan(tripId, planId, accessToken)
            .then(addSuggestion)
            .catch(reason => setError(errorMessage(reason)));
        },
      }
    );
    agentRef.current = run.agent;
    void run.finished
      .catch(reason => {
        if (!cancelRequested.current) {
          setActive(current =>
            current ? { ...current, stage: 'Lỗi' } : current
          );
          setError(errorMessage(reason));
        }
      })
      .finally(async () => {
        try {
          await refreshRequests(tripId, accessToken);
        } catch (reason) {
          setError(errorMessage(reason));
        }
        agentRef.current = null;
        setActive(null);
      });
  };

  const send = () => {
    const text = draft.trim();
    if (!text) return;
    setDraft('');
    startRun({ text, body: text });
  };

  const cancel = async () => {
    if (!tripId || !accessToken || !active?.id) return;
    setCancelling(true);
    setError('');
    cancelRequested.current = true;
    try {
      await assistantApi.cancel(tripId, active.id, accessToken);
      // Abort only after Gin committed the cancel; disconnect alone never cancels a run.
      agentRef.current?.abortRun();
      await refreshRequests(tripId, accessToken);
      setActive(null);
    } catch (reason) {
      cancelRequested.current = false;
      setError(errorMessage(reason));
    } finally {
      setCancelling(false);
    }
  };

  const suggest = async () => {
    if (!tripId || !accessToken) return;
    setSuggesting(true);
    setError('');
    try {
      const plan = await assistantApi.suggest(
        tripId,
        {
          days,
          budgetVnd,
          ...(startDate ? { startDate } : {}),
        },
        accessToken
      );
      addSuggestion(plan);
    } catch (reason) {
      setError(errorMessage(reason));
    } finally {
      setSuggesting(false);
    }
  };

  const keep = async (planId: string, name: string) => {
    if (!tripId || !accessToken) return;
    setError('');
    try {
      const plan = await assistantApi.keep(tripId, planId, name, accessToken);
      addSuggestion(plan);
      await refreshKeptPlans(tripId, accessToken);
    } catch (reason) {
      setError(errorMessage(reason));
    }
  };

  const openKeptPlan = async (planId: string) => {
    if (!tripId || !accessToken) return;
    try {
      addSuggestion(await assistantApi.getPlan(tripId, planId, accessToken));
    } catch (reason) {
      setError(errorMessage(reason));
    }
  };

  return (
    <div className='container-app space-y-6 py-6'>
      <header className='rounded-xl border border-amber-300 bg-amber-50 p-5'>
        <p className='text-xs font-bold tracking-wide text-amber-800 uppercase'>
          Mock độc lập · Slice 4 / Ticket 07
        </p>
        <h1 className='mt-1 text-2xl font-bold'>
          Trợ lý AI &amp; phương án chuyến đi
        </h1>
        <p className='mt-2 max-w-3xl text-sm text-muted-foreground'>
          Trang tham chiếu cho đội frontend, không phải trang chuyến đi
          production. Dùng phiên đăng nhập của app; chỉ dán token Gin khi cần
          thử bằng tài khoản khác. Token chỉ nằm trong bộ nhớ trang.
        </p>
      </header>

      <form
        className='grid gap-3 rounded-xl border bg-card p-4 lg:grid-cols-[1fr_1fr_auto] lg:items-end'
        onSubmit={async event => {
          event.preventDefault();
          if (active) return;
          const pasted = tokenInput.trim();
          let token = pasted;
          if (!token) {
            // No pasted token: use the session from the app's normal login.
            token =
              getAccessToken() ??
              (await refreshSession().then(getAccessToken, () => null)) ??
              '';
          }
          if (!token) {
            setError(
              'Chưa đăng nhập: đăng nhập ở /login (ví dụ /login?next=/mock/trip) rồi quay lại, hoặc dán access token.'
            );
            return;
          }
          let id = tripInput.trim();
          if (!id) {
            // No trip yet: create one so testing needs no manual setup.
            try {
              const trip = await assistantApi.createTrip(
                `Chuyến đi thử ${new Date().toLocaleString('vi-VN')}`,
                token
              );
              id = trip.id;
            } catch (reason) {
              setError(errorMessage(reason));
              return;
            }
            setTripInput(id);
            // Keep the trip on reload.
            window.history.replaceState(null, '', `?tripId=${id}`);
          }
          setUseSession(!pasted);
          setSuggestions([]);
          setParameters(null);
          setTokenInput('');
          setAccessToken(token);
          setTripId(id);
          load(id, token);
        }}
      >
        <div className='space-y-1.5'>
          <Label htmlFor='mock-trip-id'>Trip ID (UUID)</Label>
          <Input
            id='mock-trip-id'
            value={tripInput}
            placeholder='Để trống để tạo chuyến đi mới'
            onChange={event => setTripInput(event.target.value)}
          />
        </div>
        <div className='space-y-1.5'>
          <Label htmlFor='mock-gin-token'>Gin access token (chỉ dev)</Label>
          <Input
            type='password'
            autoComplete='off'
            value={tokenInput}
            id='mock-gin-token'

            onChange={event => setTokenInput(event.target.value)}
            placeholder={
              accessToken
                ? 'Đã nhận token cho phiên này'
                : 'Để trống nếu đã đăng nhập trên app'
            }
          />
          <p className='text-xs text-muted-foreground'>
            Không lưu localStorage, không ghi log, không đưa vào URL.
          </p>
        </div>
        <Button type='submit' disabled={Boolean(active)}>
          Mở chuyến đi
        </Button>
      </form>

      {error && (
        <p
          role='alert'
          className='rounded-md border border-destructive/40 bg-destructive-tint p-3 text-sm text-destructive'
        >
          {error}
        </p>
      )}
      {loading && (
        <p className='text-sm text-muted-foreground'>Đang tải dữ liệu…</p>
      )}

      {tripId && accessToken && parameters && (
        <CurrentPlanParameters parameters={parameters} />
      )}

      {tripId && accessToken && (
        <div className='grid items-start gap-6 xl:grid-cols-2'>
          <div className='space-y-6'>
            <section
              aria-labelledby='request-title'
              className='rounded-xl border bg-card p-5'
            >
              <h2 id='request-title' className='text-lg font-bold'>
                Yêu cầu hệ thống riêng tư
              </h2>
              <p className='mt-1 text-sm text-muted-foreground'>
                Chỉ bạn thấy yêu cầu và câu trả lời này. Gin xây dựng lại lịch
                sử của riêng bạn.
              </p>
              <div className='mt-4 space-y-1.5'>
                <Label htmlFor='private-request'>Yêu cầu riêng tư</Label>
                <Textarea
                  rows={4}
                  value={draft}
                  id='private-request'
                  disabled={Boolean(active)}
                  onChange={event => setDraft(event.target.value)}
                  placeholder='Ví dụ: Gợi ý 2 ngày ở Hoàn Kiếm, ngân sách 1,5 triệu…'
                />
              </div>
              <div className='mt-3 flex gap-2'>
                <Button
                  onClick={send}
                  disabled={!draft.trim() || Boolean(active)}
                >
                  Gửi yêu cầu
                </Button>
                {active && (
                  <Button
                    onClick={cancel}
                    variant='outline'
                    disabled={!active.id || cancelling}
                  >
                    {cancelling ? 'Đang hủy…' : 'Hủy yêu cầu'}
                  </Button>
                )}
              </div>
              {active && (
                <div
                  aria-live='polite'
                  className='mt-4 rounded-lg bg-secondary/60 p-4'
                >
                  <p className='text-sm font-medium'>{active.body}</p>
                  <p
                    role='status'
                    className='mt-2 text-xs font-semibold text-primary'
                  >
                    {active.stage}
                  </p>
                  {active.answer && (
                    <p className='mt-3 text-sm whitespace-pre-wrap'>
                      {active.answer}
                    </p>
                  )}
                </div>
              )}
            </section>

            <section aria-labelledby='history-title'>
              <h2 id='history-title' className='text-lg font-bold'>
                Lịch sử của riêng bạn
              </h2>
              {!loading && requests.length === 0 ? (
                <p className='mt-3 text-sm text-muted-foreground'>
                  Chưa có yêu cầu nào.
                </p>
              ) : (
                <ol className='mt-3 space-y-3'>
                  {requests.map(request => (
                    <li
                      key={request.id}
                      className='rounded-lg border bg-card p-4'
                    >
                      <div className='flex flex-wrap items-start justify-between gap-2'>
                        <p className='text-sm font-medium'>{request.body}</p>
                        <span className='text-xs font-semibold'>
                          {STATUS_LABELS[request.status]}
                        </span>
                      </div>
                      {request.retryOfId && (
                        <p className='mt-1 text-xs text-muted-foreground'>
                          Chạy lại từ yêu cầu {request.retryOfId}
                        </p>
                      )}
                      {request.answer && (
                        <p className='mt-3 text-sm whitespace-pre-wrap'>
                          {request.answer}
                        </p>
                      )}
                      {request.result?.pendingQuestion && (
                        <AskUserForm
                          request={request}
                          disabled={Boolean(active)}
                          onSubmit={(toolCallId, answers) =>
                            startRun({
                              answer: { answers, toolCallId },
                              body: 'Trả lời câu hỏi của trợ lý',
                            })
                          }
                        />
                      )}
                      {request.result?.error && (
                        <p className='mt-2 text-sm text-destructive'>
                          {request.result.error}
                        </p>
                      )}
                      {(request.status === 'failed' ||
                        request.status === 'cancelled') && (
                        <Button
                          size='sm'
                          className='mt-3'
                          variant='outline'
                          disabled={Boolean(active)}
                          onClick={() =>
                            startRun({
                              body: request.body,
                              retryOf: request.id,
                            })
                          }
                        >
                          Thử lại
                        </Button>
                      )}
                    </li>
                  ))}
                </ol>
              )}
            </section>
          </div>

          <div className='space-y-6'>
            <section
              aria-labelledby='suggest-title'
              className='rounded-xl border bg-card p-5'
            >
              <h2 id='suggest-title' className='text-lg font-bold'>
                Gợi ý trực tiếp từ solver
              </h2>
              <div className='mt-4 grid gap-3 sm:grid-cols-3'>
                <div className='space-y-1.5'>
                  <Label htmlFor='suggest-days'>Số ngày</Label>
                  <Input
                    max={7}
                    min={1}
                    value={days}
                    type='number'
                    id='suggest-days'
                    onChange={event => setDays(event.target.valueAsNumber)}
                  />
                </div>
                <div className='space-y-1.5'>
                  <Label htmlFor='suggest-budget'>Ngân sách (VND)</Label>
                  <Input
                    min={1}
                    type='number'
                    value={budgetVnd}
                    id='suggest-budget'
                    onChange={event => setBudgetVnd(event.target.valueAsNumber)}
                  />
                </div>
                <div className='space-y-1.5'>
                  <Label htmlFor='suggest-date'>Ngày bắt đầu (tuỳ chọn)</Label>
                  <Input
                    type='date'
                    id='suggest-date'
                    value={startDate}
                    onChange={event => setStartDate(event.target.value)}
                  />
                </div>
              </div>
              <Button
                className='mt-4'
                onClick={suggest}
                disabled={suggesting || days < 1 || budgetVnd < 1}
              >
                {suggesting ? 'Đang giải…' : 'Gợi ý phương án'}
              </Button>
            </section>

            <section aria-labelledby='suggestions-title'>
              <h2 id='suggestions-title' className='text-lg font-bold'>
                Phương án đã nhận
              </h2>
              {suggestions.length === 0 ? (
                <p className='mt-3 text-sm text-muted-foreground'>
                  Phương án từ nút gợi ý hoặc công cụ AI sẽ hiện ở đây.
                </p>
              ) : (
                <div className='mt-3 space-y-4'>
                  {suggestions.map(plan => (
                    <PlanCard
                      plan={plan}
                      key={plan.id}
                      onKeep={name => keep(plan.id, name)}
                    />
                  ))}
                </div>
              )}
            </section>

            <section
              aria-labelledby='kept-title'
              className='rounded-xl border bg-card p-5'
            >
              <h2 id='kept-title' className='text-lg font-bold'>
                Phương án nhóm đã giữ
              </h2>
              {keptPlans.length === 0 ? (
                <p className='mt-3 text-sm text-muted-foreground'>
                  Chưa có phương án nào được giữ.
                </p>
              ) : (
                <ul className='mt-3 space-y-2'>
                  {keptPlans.map(plan => (
                    <li
                      key={plan.id}
                      className='flex items-center justify-between gap-3 rounded-lg bg-secondary/60 p-3'
                    >
                      <div>
                        <p className='text-sm font-semibold'>{plan.title}</p>
                        <p className='mt-1 text-xs text-muted-foreground'>
                          {formatVnd(plan.totalCostVnd)}
                          {plan.keptByName
                            ? ` · Giữ bởi ${plan.keptByName}`
                            : ''}
                        </p>
                      </div>
                      <Button
                        size='sm'
                        variant='outline'
                        onClick={() => openKeptPlan(plan.id)}
                      >
                        Xem
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </div>
        </div>
      )}
    </div>
  );
}
