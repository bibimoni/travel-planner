import type { Trip } from '@/modules/trips/types';

import { it, vi, expect, describe } from 'vitest';
import userEvent from '@testing-library/user-event';
import { render, screen } from '@testing-library/react';

import { TripProgress } from './TripOverview';

const user = (id: string) => ({ id, username: id, fullName: id });
const trip = (confirmedCount: number): Trip => ({
  id: 't1',
  location: '',
  endDate: null,
  confirmedCount,
  coverUrl: null,
  name: 'Hà Nội',
  startDate: null,
  archived: false,
  description: '',
  hasUnread: false,
  scheduleId: null,
  keptPlanCount: 0,
  myRole: 'leader',
  status: 'planning',
  lastActivityAt: '',
  myDeclaration: 'confirmed',
  members: [user('an'), user('binh')],
});

const show = (confirmedCount: number) => {
  const onSuggest = vi.fn();
  render(
    <TripProgress
      keptCount={0}
      onDeclare={() => {}}
      onSuggest={onSuggest}
      trip={trip(confirmedCount)}
    />
  );
  return onSuggest;
};

describe('Gợi ý phương án on the progress card', () => {
  it('is disabled and says why while a khai báo is missing', () => {
    show(1);
    expect(
      screen.getByRole('button', { name: 'Gợi ý phương án' })
    ).toBeDisabled();
    expect(
      screen.getByText(/Còn 1 thành viên chưa xác nhận khai báo/)
    ).toBeInTheDocument();
  });

  it('opens once everyone has confirmed', async () => {
    const onSuggest = show(2);
    await userEvent.click(
      screen.getByRole('button', { name: 'Gợi ý phương án' })
    );
    expect(onSuggest).toHaveBeenCalledOnce();
  });
});
