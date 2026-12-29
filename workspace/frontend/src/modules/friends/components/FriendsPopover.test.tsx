import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { it, vi, expect, describe, afterEach, beforeEach } from 'vitest';
import { render, screen, within, waitFor } from '@testing-library/react';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';

import { FriendsPopover } from './FriendsPopover';

const previousAdapter = http.defaults.adapter;

beforeEach(() => {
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

const renderFriends = () =>
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <FriendsPopover />
    </QueryClientProvider>
  );

describe('FriendsPopover', () => {
  it('manages friends, received, sent requests, and inline add-friend without a separate page', async () => {
    const { sent } = serveGin({
      'POST /friends/requests': () => ({ data: {} }),
      'DELETE /friends/u-binh': () => ({ data: null }),
      'DELETE /friends/requests/u-dung': () => ({ data: null }),
      'QUERY /users/search': () => ({
        data: [
          {
            relation: 'none',
            user: { id: 'u-ha', avatarUrl: null, displayName: 'Thu Hà' },
          },
        ],
      }),
      'GET /friends': () => ({
        data: [
          {
            since: '2026-05-10T00:00:00Z',
            user: {
              id: 'u-binh',
              avatarUrl: null,
              displayName: 'Trần Bình',
            },
          },
        ],
      }),
      'GET /friends/requests': () => ({
        data: {
          received: [
            {
              requestedAt: new Date().toISOString(),
              user: { id: 'u-chi', avatarUrl: null, displayName: 'Lê Chi' },
            },
          ],
          sent: [
            {
              requestedAt: new Date().toISOString(),
              user: { id: 'u-dung', avatarUrl: null, displayName: 'Phạm Dũng' },
            },
          ],
        },
      }),
    });

    const user = userEvent.setup();
    renderFriends();

    const trigger = await screen.findByRole('button', {
      name: 'Bạn bè, 1 lời mời',
    });
    await user.click(trigger);

    expect(
      screen.queryByRole('link', { name: /Quản lý bạn bè/ })
    ).not.toBeInTheDocument();
    expect(screen.getByText('Trần Bình')).toBeVisible();

    // Switch to received and sent tabs right inside the popover.
    await user.click(screen.getByRole('tab', { name: /Lời mời/ }));
    expect(screen.getByText('Lê Chi')).toBeVisible();

    await user.click(screen.getByRole('tab', { name: /Đã gửi/ }));
    expect(screen.getByText('Phạm Dũng')).toBeVisible();

    // Revoke a sent request with confirmation.
    await user.click(screen.getByRole('button', { name: 'Thu hồi' }));
    const revokeDialog = await screen.findByRole('alertdialog');
    await user.click(
      within(revokeDialog).getByRole('button', { name: 'Thu hồi' })
    );
    await waitFor(() =>
      expect(sent('DELETE', '/friends/requests/u-dung')).toHaveLength(1)
    );

    // Reopen and use inline Add Friend without stacking another modal.
    await user.click(trigger);
    await user.click(screen.getByRole('button', { name: 'Thêm bạn' }));
    await user.type(
      screen.getByLabelText('Tìm bạn theo email'),
      'ha@example.com'
    );
    await screen.findByText('Thu Hà');
    await user.click(screen.getByRole('button', { name: 'Kết bạn' }));
    await waitFor(() =>
      expect(sent('POST', '/friends/requests')).toEqual([{ user_id: 'u-ha' }])
    );
    expect(screen.getByRole('status')).toHaveTextContent('Thu Hà');

    // Back to friends list and unfriend with confirmation.
    await user.click(
      screen.getByRole('button', { name: 'Quay lại danh sách bạn bè' })
    );
    await user.click(screen.getByRole('tab', { name: /Bạn bè/ }));
    await user.click(
      screen.getByRole('button', { name: 'Hủy kết bạn với Trần Bình' })
    );
    const unfriendDialog = await screen.findByRole('alertdialog');
    await user.click(
      within(unfriendDialog).getByRole('button', { name: 'Hủy kết bạn' })
    );
    await waitFor(() =>
      expect(sent('DELETE', '/friends/u-binh')).toHaveLength(1)
    );
  });
});
