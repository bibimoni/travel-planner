import type { AxiosAdapter } from 'axios';
import type { AssistantSuggestions } from '../types';

import { useState } from 'react';

import { it, vi, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { render, screen, within, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { setAccessToken } from '@/shared/lib/session';

import { AssistantPlanResults } from './AssistantPlanResults';
import { AssistantSuggestDialog } from './AssistantSuggestDialog';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}`;
const firstPlan = {
  id: 'plan-1',
  trip_id: tripId,
  status: 'suggested',
  end_date: '2026-12-20',
  total_cost_vnd: 350000,
  start_date: '2026-12-20',
  title: 'Dạo quanh Hồ Gươm',
  days: [
    {
      day: 1,
      items: [
        {
          day: 1,
          seq: 1,
          place_id: 'place',
          est_cost_vnd: 30000,
          place_name: 'Đền Ngọc Sơn',
          arrive_at: '2026-12-20T08:00:00+07:00',
          depart_at: '2026-12-20T09:00:00+07:00',
        },
      ],
    },
  ],
};
const secondPlan = { ...firstPlan, id: 'plan-2', title: 'Khám phá phố cổ' };
const finalAnswer = 'Mình đã tìm được hai phương án phù hợp.';

function sse(id: string, events: object[]) {
  return new Response(
    [
      { runId: id, threadId: tripId, type: 'RUN_STARTED' },
      ...events,
      { runId: id, threadId: tripId, type: 'RUN_FINISHED' },
    ]
      .map(event => `event: message\ndata: ${JSON.stringify(event)}\n\n`)
      .join(''),
    {
      headers: { 'Content-Type': 'text/event-stream' },
    }
  );
}

function TripItinerary() {
  const [open, setOpen] = useState(false);
  const [result, setResult] = useState<null | AssistantSuggestions>(null);
  return (
    <>
      <AssistantPlanResults
        tripId={tripId}
        result={result}
        readOnly={false}
        onPlanKept={() => {}}
        onSuggest={() => setOpen(true)}
        onHideResult={() => setResult(null)}
      />
      {open && (
        <AssistantSuggestDialog
          tripId={tripId}
          onClose={() => setOpen(false)}
          onResult={items => {
            setResult(items);
            setOpen(false);
          }}
        />
      )}
    </>
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  setAccessToken(null);
});

it('confirms Gin’s question, shows all AI plans and saves one to the group list', async () => {
  const fetchMock = vi
    .fn()
    .mockResolvedValueOnce(sse('review', []))
    .mockResolvedValueOnce(
      sse('solved', [
        {
          toolCallId: 'solve',
          type: 'TOOL_CALL_START',
          toolCallName: 'suggest_itinerary',
        },
        { toolCallId: 'solve', type: 'TOOL_CALL_END' },
        {
          role: 'tool',
          toolCallId: 'solve',
          type: 'TOOL_CALL_RESULT',
          messageId: 'tool-result',
          content: JSON.stringify({
            plan_id: firstPlan.id,
            plans: [{ plan_id: firstPlan.id }, { plan_id: secondPlan.id }],
          }),
        },
      ])
    );
  vi.stubGlobal('fetch', fetchMock);
  let kept: undefined | typeof firstPlan;
  const routes: Record<string, () => unknown> = {
    [`${base}/plan-parameters`]: () => ({}),
    [`${base}/plans/plan-1`]: () => firstPlan,
    [`${base}/plans/plan-2`]: () => secondPlan,
    [`${base}/plans`]: () => ({ plans: kept ? [kept] : [] }),
    '/auth/refresh': () => ({ access_token: 'session-token' }),
    [`${base}/plans/plan-1/keep`]: () => {
      kept = { ...firstPlan, status: 'kept', title: 'Lịch nhóm cuối tuần' };
      return kept;
    },
    [`${base}/system-requests`]: () => ({
      page: 1,
      page_size: 50,
      requests: [
        {
          id: 'review',
          status: 'completed',
          result: { pending_question: 'review-form' },
          tool_calls: [
            {
              tool_name: 'ask_user',
              tool_call_id: 'review-form',
              args: {
                kind: 'plan_parameters',
                questions: [
                  {
                    type: 'vnd',
                    value: 500000,
                    id: 'budget_vnd',
                    prompt: 'Ngân sách',
                  },
                ],
              },
            },
          ],
        },
        { id: 'solved', status: 'completed', answer: finalAnswer },
      ],
    }),
  };
  const adapter = vi.fn<AxiosAdapter>(async config => ({
    config,
    status: 200,
    headers: {},
    statusText: 'OK',
    data: { success: true, data: routes[config.url!]?.() },
  }));
  const previousAdapter = http.defaults.adapter;
  http.defaults.adapter = adapter;
  try {
    const user = userEvent.setup();
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    render(
      <QueryClientProvider client={client}>
        <TripItinerary />
      </QueryClientProvider>
    );
    await user.click(screen.getByRole('button', { name: 'Gợi ý phương án' }));
    const dialog = screen.getByRole('dialog');
    await user.type(
      within(dialog).getByLabelText(/Thêm điều kiện/),
      'Cho mình hai phương án'
    );
    await user.click(
      within(dialog).getByRole('button', { name: 'Gợi ý phương án' })
    );
    expect(await within(dialog).findByLabelText('Ngân sách')).toHaveValue(
      500000
    );
    await user.click(
      within(dialog).getByRole('button', { name: 'Xác nhận tham số' })
    );
    const result = await screen.findByRole('region', {
      name: 'Gợi ý cho riêng bạn',
    });
    expect(result).toHaveTextContent(finalAnswer);
    expect(result).toHaveTextContent(secondPlan.title);
    expect(fetchMock.mock.calls[0]?.[0]).toBe(`/api/v1${base}/system-requests`);
    expect(
      JSON.parse(fetchMock.mock.calls[0]?.[1].body).messages[0].content
    ).toContain('Cho mình hai phương án');
    expect(JSON.parse(fetchMock.mock.calls[1]?.[1].body)).toMatchObject({
      messages: [],
      answer: { tool_call_id: 'review-form', answers: { budget_vnd: 500000 } },
    });
    await user.click(within(result).getAllByText(firstPlan.title)[0]!);
    const preview = within(result)
      .getByRole('heading', { name: firstPlan.title })
      .closest('article')!;
    expect(within(preview).getByText('Đền Ngọc Sơn')).toBeVisible();
    await user.type(
      within(preview).getByLabelText('Tên phương án'),
      'Lịch nhóm cuối tuần'
    );
    await user.click(
      within(preview).getByRole('button', { name: 'Giữ phương án' })
    );
    await waitFor(() => {
      expect(
        screen.getByRole('heading', { name: 'Phương án đã giữ · 1' })
      ).toBeVisible();
    });
    expect(adapter).toHaveBeenCalledWith(
      expect.objectContaining({
        method: 'post',
        url: `${base}/plans/plan-1/keep`,
        data: JSON.stringify({ name: 'Lịch nhóm cuối tuần' }),
      })
    );
  } finally {
    http.defaults.adapter = previousAdapter;
  }
});
