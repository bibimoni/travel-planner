import type { TripSummary } from '@/modules/trips/types';

import userEvent from '@testing-library/user-event';
import { it, vi, expect, describe, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';

import { dateAfter } from '@/shared/lib/format';

import { TripsListPage } from './TripsListPage';

const useTrips = vi.hoisted(() => vi.fn());
vi.mock('@/modules/trips/services/trips.query', () => ({ useTrips }));

const trip = (id: string, over: Partial<TripSummary> = {}): TripSummary => ({
  id,
  name: id,
  endDate: null,
  coverUrl: null,
  archived: false,
  startDate: null,
  hasUnread: false,
  keptPlanCount: 0,
  myRole: 'leader',
  confirmedCount: 1,
  status: 'planning',
  myDeclaration: 'confirmed',
  lastActivityAt: '2026-01-01T00:00:00Z',
  members: [{ id: 'an', username: 'an', fullName: 'An' }],
  ...over,
});

const load = (items: TripSummary[]) =>
  useTrips.mockReturnValue({ data: { items } });
const names = () =>
  screen
    .getAllByRole('listitem')
    .map(li => li.querySelector('h3, strong')!.textContent);

describe('TripsListPage (UC-05-0003)', () => {
  beforeEach(() => void useTrips.mockReset());

  it('puts the trip under way first, then the nearest, and ended trips last', () => {
    load([
      trip('ended', { status: 'ended' }),
      trip('undated'),
      trip('dated', { startDate: dateAfter(9) }),
      trip('archived', { archived: true, lastActivityAt: '2025-01-01' }),
      trip('upcoming', { status: 'not_started', startDate: dateAfter(20) }),
      trip('going', { status: 'ongoing', startDate: dateAfter(0) }),
    ]);
    render(<TripsListPage />);
    expect(names()).toEqual([
      'going',
      'upcoming',
      'dated',
      'undated',
      'ended',
      'archived',
    ]);
  });

  it('shows the dates even when there is a message', () => {
    load([
      trip('t', {
        startDate: '2027-01-02',
        lastMessage: { text: 'Đi thôi', authorName: 'Bình' },
      }),
    ]);
    render(<TripsListPage />);
    expect(screen.getByText(/02\/01/)).toBeVisible();
    expect(screen.getByText('Bình: Đi thôi')).toBeVisible();
  });

  it('flags a planned trip only once its last day is over', () => {
    load([
      trip('past', { endDate: dateAfter(-1), startDate: dateAfter(-3) }),
      trip('today', { endDate: dateAfter(0), startDate: dateAfter(-1) }),
    ]);
    render(<TripsListPage />);
    expect(screen.getAllByText('Ngày đi đã qua')).toHaveLength(1);
  });

  it('filters by state without asking the server again', async () => {
    load([trip('planned'), trip('done', { status: 'ended' })]);
    render(<TripsListPage />);
    await userEvent.click(screen.getByRole('radio', { name: /Đã kết thúc/ }));
    expect(names()).toEqual(['done']);
    expect(
      useTrips.mock.calls.every(([filter]) => filter.status === undefined)
    ).toBe(true);
  });

  it('searches by name and offers the way back when nothing matches', async () => {
    useTrips.mockImplementation(({ q }) => ({
      data: { items: q ? [] : [trip('Huế')] },
    }));
    render(<TripsListPage />);
    await userEvent.type(screen.getByLabelText('Tìm chuyến đi'), 'xyz');
    await waitFor(() =>
      expect(screen.getByText('Không có chuyến đi nào khớp')).toBeVisible()
    );
    await userEvent.click(
      screen.getByRole('button', { name: 'Xem tất cả chuyến đi' })
    );
    await waitFor(() => expect(names()).toEqual(['Huế']));
  });
});
