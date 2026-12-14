import { it, vi, expect, describe, afterEach } from 'vitest';

import { runAssistantRequest } from './assistant.runner';

const sse = (events: object[]) =>
  events.map(event => `data: ${JSON.stringify(event)}\n\n`).join('');

const response = (events: object[]) =>
  new Response(sse(events), {
    status: 200,
    headers: { 'Content-Type': 'text/event-stream' },
  });

describe('runAssistantRequest', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('uses HttpAgent for Gin SSE and emits answer, stages and solver plan id', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      response([
        { threadId: 'trip-1', runId: 'server-run', type: 'RUN_STARTED' },
        { stepName: 'thinking', type: 'STEP_STARTED' },
        {
          toolCallId: 'tool-1',
          type: 'TOOL_CALL_START',
          toolCallName: 'suggest_itinerary',
        },
        { toolCallId: 'tool-1', type: 'TOOL_CALL_END' },
        {
          role: 'tool',
          toolCallId: 'tool-1',
          type: 'TOOL_CALL_RESULT',
          messageId: 'tool-message',
          content: JSON.stringify({
            data: {
              plan_id: 'plan-1',
              plans: [{ plan_id: 'plan-1' }, { plan_id: 'plan-2' }],
            },
          }),
        },
        { role: 'assistant', messageId: 'answer', type: 'TEXT_MESSAGE_START' },
        {
          delta: 'Hoàn Kiếm ',
          messageId: 'answer',
          type: 'TEXT_MESSAGE_CONTENT',
        },
        { delta: '2 ngày.', messageId: 'answer', type: 'TEXT_MESSAGE_CONTENT' },
        { messageId: 'answer', type: 'TEXT_MESSAGE_END' },
        { stepName: 'thinking', type: 'STEP_FINISHED' },
        { threadId: 'trip-1', runId: 'server-run', type: 'RUN_FINISHED' },
      ])
    );
    vi.stubGlobal('fetch', fetchMock);
    const events = vi.fn();
    const answer = vi.fn();
    const plan = vi.fn();
    const run = runAssistantRequest(
      'trip-1',
      { accessToken: 'gin-access-token', text: 'Gợi ý hai ngày ở Hoàn Kiếm' },
      { onPlan: plan, onStage: events, onAnswer: answer, onRunStarted: vi.fn() }
    );

    await run.finished;

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/trips/trip-1/system-requests');
    expect(init.method).toBe('POST');
    expect(init.credentials).toBe('include');
    expect(new Headers(init.headers).get('authorization')).toBe(
      'Bearer gin-access-token'
    );
    expect(JSON.parse(String(init.body))).toMatchObject({
      threadId: 'trip-1',
      messages: [{ role: 'user', content: 'Gợi ý hai ngày ở Hoàn Kiếm' }],
    });
    expect(answer).toHaveBeenLastCalledWith('Hoàn Kiếm 2 ngày.');
    expect(plan.mock.calls).toEqual([['plan-1'], ['plan-2']]);
    expect(events).toHaveBeenCalledWith('Đang suy nghĩ');
    expect(events).toHaveBeenCalledWith('Đang gọi công cụ: suggest_itinerary');
    expect(events).toHaveBeenCalledWith('Hoàn tất');
  });

  it('posts typed answers in the same system-request SSE run', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      response([
        { threadId: 'trip-1', runId: 'answer-run', type: 'RUN_STARTED' },
        { threadId: 'trip-1', runId: 'answer-run', type: 'RUN_FINISHED' },
      ])
    );
    vi.stubGlobal('fetch', fetchMock);
    const run = runAssistantRequest(
      'trip-1',
      {
        accessToken: 'gin-access-token',
        answer: { toolCallId: 'question-1', answers: { budget: 2000000 } },
      },
      {
        onPlan: vi.fn(),
        onStage: vi.fn(),
        onAnswer: vi.fn(),
        onRunStarted: vi.fn(),
      }
    );
    await run.finished;

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(JSON.parse(String(init.body))).toMatchObject({
      messages: [],
      answer: { tool_call_id: 'question-1', answers: { budget: 2000000 } },
    });
  });

  it('streams retries through the retry endpoint on the original request', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      response([
        { runId: 'retry-run', threadId: 'trip-1', type: 'RUN_STARTED' },
        {
          runId: 'retry-run',
          threadId: 'trip-1',
          result: 'cancelled',
          type: 'RUN_FINISHED',
        },
      ])
    );
    vi.stubGlobal('fetch', fetchMock);
    const stage = vi.fn();

    const run = runAssistantRequest(
      'trip-1',
      { retryOf: 'original-run', accessToken: 'gin-access-token' },
      {
        onStage: stage,
        onPlan: vi.fn(),
        onAnswer: vi.fn(),
        onRunStarted: vi.fn(),
      }
    );
    await run.finished;

    expect(fetchMock.mock.calls[0]?.[0]).toBe(
      '/api/v1/trips/trip-1/system-requests/original-run/retry'
    );
    expect(stage).toHaveBeenCalledWith('Đã hủy');
  });
});
