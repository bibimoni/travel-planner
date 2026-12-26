import type { Trip } from '../../types';

import userEvent from '@testing-library/user-event';
import { it, vi, expect, describe, afterEach } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { authKeys } from '@/modules/auth/services/auth.query';

import { TripDetailsDialog } from './TripDetailsDialog';

vi.mock('next/navigation', () => ({ useRouter: () => ({ replace: vi.fn() }) }));

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';

const member = (id: string, fullName: string, role: 'leader' | 'member') => ({
  role,
  declaration: 'none' as const,
  joinedAt: '2030-01-01T00:00:00+07:00',
  user: { id, fullName, username: fullName },
});

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

describe('loại thành viên', () => {
  it.each([
    ['confirmed', 1],
    ['none', 0],
  ])(
    'with a %s declaration before chốt, warns about suggesting again %i time',
    async (status, warnings) => {
      serveGin({
        [`GET /trips/${tripId}/requirements/me`]: () => ({
          data: { user_id: 'lan' },
        }),
        [`GET /trips/${tripId}/requirements`]: () => ({
          data: {
            members: [{ status, user_id: 'vu', display_name: 'Vũ' }],
          },
        }),
      });
      const client = new QueryClient({
        defaultOptions: { queries: { retry: false } },
      });
      client.setQueryData(authKeys.me, { id: 'lan' });
      const user = userEvent.setup();
      render(
        <QueryClientProvider client={client}>
          <TripDetailsDialog
            open
            tab='members'
            readOnly={false}
            onInvite={() => {}}
            onTabChange={() => {}}
            onOpenChange={() => {}}
            members={[
              member('lan', 'Lan', 'leader'),
              member('vu', 'Vũ', 'member'),
            ]}
            trip={
              {
                id: tripId,
                name: 'Phố cổ',
                archived: false,
                myRole: 'leader',
                status: 'planning',
              } as Trip
            }
          />
        </QueryClientProvider>
      );

      await user.click(screen.getByRole('button', { name: 'Loại Vũ' }));
      const confirm = await screen.findByRole('alertdialog');
      await vi.waitFor(() => expect(client.isFetching()).toBe(0));

      expect(
        within(confirm).queryAllByText(/gợi ý lại phương án/)
      ).toHaveLength(warnings);
    }
  );
});
