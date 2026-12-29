import userEvent from '@testing-library/user-event';
import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { it, vi, expect, describe, afterEach, beforeEach } from 'vitest';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';

import { NotificationBell } from './NotificationBell';

const push = vi.fn();

vi.mock('next/navigation', () => ({
  usePathname: () => '/home',
  useRouter: () => ({ push }),
}));

vi.mock('@/shared/lib/sse', () => ({
  streamSse: () => Promise.resolve(),
}));

const previousAdapter = http.defaults.adapter;

beforeEach(() => {
  push.mockReset();
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      media: query,
      matches: true,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  });
});

afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

const renderBell = (props: Parameters<typeof NotificationBell>[0] = {}) =>
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <NotificationBell {...props} />
    </QueryClientProvider>
  );

describe('NotificationBell', () => {
  it('opens in a popover with no separate page link and routes friend notifications in place', async () => {
    const onOpenFriends = vi.fn();
    serveGin({
      'POST /notifications/n-req/open': () => ({
        data: {
          read: true,
          id: 'n-req',
          available: true,
          title: 'Lời mời kết bạn',
          link: '/friends/requests',
          type: 'friend_request.received',
          createdAt: new Date().toISOString(),
          body: 'Trần Bình muốn kết bạn với bạn',
        },
      }),
      'POST /notifications/n-trip/open': () => ({
        data: {
          read: true,
          id: 'n-trip',
          available: true,
          link: '/trips/t-1',
          type: 'plan.finalized',
          title: 'Lịch trình đã chốt',
          body: 'Phương án Bờ hồ đang có hiệu lực',
          createdAt: new Date(Date.now() - 86_400_000).toISOString(),
        },
      }),
      'GET /notifications': () => ({
        data: {
          page: 1,
          total: 3,
          pageSize: 50,
          items: [
            {
              id: 'n-req',
              read: false,
              title: 'Lời mời kết bạn',
              link: '/friends/requests',
              type: 'friend_request.received',
              createdAt: new Date().toISOString(),
              body: 'Trần Bình muốn kết bạn với bạn',
            },
            {
              id: 'n-acc',
              read: false,
              link: '/friends',
              title: 'Đã kết bạn',
              type: 'friend_request.accepted',
              body: 'Lê Chi đã chấp nhận lời mời',
              createdAt: new Date().toISOString(),
            },
            {
              read: true,
              id: 'n-trip',
              link: '/trips/t-1',
              type: 'plan.finalized',
              title: 'Lịch trình đã chốt',
              body: 'Phương án Bờ hồ đang có hiệu lực',
              createdAt: new Date(Date.now() - 86_400_000).toISOString(),
            },
          ],
        },
      }),
    });

    const user = userEvent.setup();
    renderBell({ onOpenFriends });

    const trigger = await screen.findByRole('button', {
      name: 'Thông báo, 2 chưa đọc',
    });
    await user.click(trigger);

    expect(
      screen.queryByRole('link', { name: /Xem tất cả/ })
    ).not.toBeInTheDocument();
    expect(screen.getByText('Hôm nay')).toBeVisible();
    expect(screen.getByText('Trước đó')).toBeVisible();

    await user.click(screen.getByRole('tab', { name: 'Chưa đọc' }));
    expect(screen.queryByText(/Phương án Bờ hồ/)).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Trần Bình/ }));
    await waitFor(() => expect(onOpenFriends).toHaveBeenCalledWith('received'));
    expect(push).not.toHaveBeenCalled();

    await user.click(trigger);
    await user.click(screen.getByRole('tab', { name: 'Tất cả' }));
    await user.click(screen.getByRole('button', { name: /Phương án Bờ hồ/ }));
    await waitFor(() => expect(push).toHaveBeenCalledWith('/trips/t-1'));
  });
});
