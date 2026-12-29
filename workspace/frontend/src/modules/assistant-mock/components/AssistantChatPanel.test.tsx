import type { AxiosAdapter } from 'axios';

import { it, vi, expect } from 'vitest';
import userEvent from '@testing-library/user-event';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { setAccessToken } from '@/shared/lib/session';

import { AssistantChatPanel } from './AssistantChatPanel';

it('streams a private AI request and restores the answer from private history', async () => {
  const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
  const path = `/trips/${tripId}/system-requests`;
  const question = 'Mình nên đi đâu vào buổi sáng?';
  const answer = 'Bạn có thể bắt đầu ở Hồ Gươm.';
  const requests: object[] = [];
  const fetchApi = vi.fn(async () => {
    requests.push({ answer, id: 'run', body: question, status: 'completed' });
    const events = [
      { runId: 'run', threadId: tripId, type: 'RUN_STARTED' },
      { role: 'assistant', messageId: 'reply', type: 'TEXT_MESSAGE_START' },
      { delta: answer, messageId: 'reply', type: 'TEXT_MESSAGE_CONTENT' },
      { messageId: 'reply', type: 'TEXT_MESSAGE_END' },
      { runId: 'run', threadId: tripId, type: 'RUN_FINISHED' },
    ];
    return new Response(
      events.map(event => `data: ${JSON.stringify(event)}\n\n`).join(''),
      {
        headers: { 'Content-Type': 'text/event-stream' },
      }
    );
  });
  vi.stubGlobal('fetch', fetchApi);
  const previousAdapter = http.defaults.adapter;
  const adapter = vi.fn<AxiosAdapter>(async config => ({
    config,
    status: 200,
    headers: {},
    statusText: 'OK',
    data: {
      success: true,
      data:
        config.url === '/auth/refresh'
          ? { access_token: 'session-token' }
          : { page: 1, requests, page_size: 50 },
    },
  }));
  http.defaults.adapter = adapter;
  try {
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const user = userEvent.setup();
    const panel = (visible: boolean) => (
      <QueryClientProvider client={client}>
        <AssistantChatPanel
          tripId={tripId}
          readOnly={false}
          visible={visible}
        />
      </QueryClientProvider>
    );
    const view = render(panel(false));
    expect(adapter).not.toHaveBeenCalled();
    view.rerender(panel(true));
    await screen.findByText(/nhờ HarmoTrek AI gợi ý lịch trình/);
    await user.type(
      screen.getByRole('textbox', { name: 'Hỏi HarmoTrek AI' }),
      question
    );
    await user.click(
      screen.getByRole('button', { name: 'Gửi cho HarmoTrek AI' })
    );
    expect(await screen.findByText(answer)).toBeVisible();
    expect(fetchApi).toHaveBeenCalledWith(
      `/api/v1${path}`,
      expect.objectContaining({ method: 'POST' })
    );
    expect(
      adapter.mock.calls
        .map(([config]) => config.url)
        .every(url => url === path || url === '/auth/refresh')
    ).toBe(true);
    view.rerender(
      <QueryClientProvider client={client}>{null}</QueryClientProvider>
    );
    view.rerender(panel(true));
    expect(await screen.findByText(answer)).toBeVisible();
    expect(screen.getByText(question)).toBeVisible();
  } finally {
    http.defaults.adapter = previousAdapter;
    vi.unstubAllGlobals();
    setAccessToken(null);
  }
});
