import { it, vi, expect, describe, afterEach } from 'vitest';
import { render, screen, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { useRefreshSuggestions } from '@/modules/assistant-mock/services/suggestions.refresh';

import { MessageItem } from './MessageItem';
import { ResuggestionWatcher } from './ResuggestionWatcher';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const notice = {
  id: 'n-1',
  kind: 'event' as const,
  sentAt: '2030-05-01T10:00:00+07:00',
  text: `Nhóm vừa thay đổi nên các phương án cũ đã mất hiệu lực. Xem ở tab Lịch trình: /trips/${tripId}/itinerary`,
};

const messages = vi.hoisted(() => ({ data: [] as unknown[] }));
vi.mock('../services/chat.query', async original => ({
  ...(await original<object>()),
  useMessages: () => messages,
}));

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

describe('gợi ý lại khi nhóm thay đổi', () => {
  it('turns the end of the notice into a button to the Lịch trình tab', () => {
    render(
      <MessageItem
        readOnly
        tripId={tripId}
        message={notice}
        onReply={() => {}}
        onOpenPlan={() => {}}
        canCloseAnyPoll={false}
        onOpenDeclareTab={() => {}}
        me={{ id: 'me', fullName: 'Lan', username: 'lan' }}
      />
    );

    expect(screen.getByRole('link', { name: 'Mở lịch trình' })).toHaveAttribute(
      'href',
      `/trips/${tripId}/itinerary`
    );
    expect(screen.queryByText(/\/trips\//)).not.toBeInTheDocument();
  });

  it('calls back once for each new notice', () => {
    const onResuggested = vi.fn();
    messages.data = [
      { ...notice, id: 'other', text: 'Chuyến đi đã kết thúc.' },
    ];
    const view = render(
      <ResuggestionWatcher tripId={tripId} onResuggested={onResuggested} />
    );
    expect(onResuggested).not.toHaveBeenCalled();

    messages.data = [...messages.data, notice];
    view.rerender(
      <ResuggestionWatcher tripId={tripId} onResuggested={onResuggested} />
    );
    view.rerender(
      <ResuggestionWatcher tripId={tripId} onResuggested={onResuggested} />
    );

    expect(onResuggested).toHaveBeenCalledTimes(1);
  });

  it('marks the result already on screen and reads the lists again', async () => {
    const answer = (id: string, invalidated: boolean) => () => ({
      data: { id, days: [], invalidated, trip_id: tripId },
    });
    serveGin({
      [`GET /trips/${tripId}/plans/old`]: answer('old', true),
      [`GET /trips/${tripId}/plans/new`]: answer('new', false),
    });
    const client = new QueryClient();
    const shown = ['assistant-result', tripId, 'me'];
    client.setQueryData(shown, {
      answer: '',
      plans: [{ id: 'old' }, { id: 'new' }],
    });
    client.setQueryData(['trips', tripId, 'kept-plans'], []);
    const { result } = renderHook(() => useRefreshSuggestions(tripId), {
      wrapper: ({ children }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    });

    await result.current();

    expect(client.getQueryData(shown)).toEqual({
      answer: '',
      plans: [{ id: 'old', invalidated: true }, { id: 'new' }],
    });
    expect(
      client.getQueryState(['trips', tripId, 'kept-plans'])?.isInvalidated
    ).toBe(true);
  });
});
