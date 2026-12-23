import { it, vi, expect, afterEach } from 'vitest';
import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';

import { ComparePage } from './ComparePage';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}`;

const nav = vi.hoisted(() => ({ search: '' }));
vi.mock('next/navigation', () => ({
  useRouter: () => ({ replace: vi.fn() }),
  useSearchParams: () => new URLSearchParams(nav.search),
}));

const wirePlan = (id: string, title: string, total: number) => ({
  id,
  title,
  status: 'kept',
  trip_id: tripId,
  kept_by: 'u-an',
  total_cost_vnd: total,
  end_date: '2030-05-11',
  start_date: '2030-05-10',
  kept_by_name: 'Nguyễn An',
  days: [
    {
      day: 1,
      items: [
        {
          day: 1,
          seq: 1,
          lat: 21.03,
          lon: 105.85,
          category: 'culture',
          est_cost_vnd: 30000,
          arrive_at: '2030-05-10T08:00:00+07:00',
          depart_at: '2030-05-10T09:00:00+07:00',
          place_id: id === 'plan-a' ? 'ngoc-son' : 'bat-dan',
          place_name: id === 'plan-a' ? 'Đền Ngọc Sơn' : 'Phố Bát Đàn',
        },
      ],
    },
    {
      day: 2,
      items: [
        {
          day: 2,
          seq: 1,
          lat: 21.03,
          lon: 105.85,
          est_cost_vnd: 0,
          category: 'culture',
          place_id: 'van-mieu',
          place_name: 'Văn Miếu',
          arrive_at: '2030-05-11T08:00:00+07:00',
          depart_at: '2030-05-11T09:00:00+07:00',
        },
      ],
    },
  ],
});

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

it('compares two kept phương án of a real chuyến đi without crashing or empty values', async () => {
  serveGin({
    [`GET ${base}/plans/plan-a`]: () => ({
      data: wirePlan('plan-a', 'Bờ hồ', 500000),
    }),
    [`GET ${base}/plans/plan-b`]: () => ({
      data: wirePlan('plan-b', 'Phố nghề', 420000),
    }),
    [`GET ${base}/plans`]: () => ({
      data: {
        plans: [
          wirePlan('plan-a', 'Bờ hồ', 500000),
          wirePlan('plan-b', 'Phố nghề', 420000),
        ],
      },
    }),
  });

  render(
    <QueryClientProvider client={makeQueryClient()}>
      <ComparePage tripId={tripId} />
    </QueryClientProvider>
  );

  expect(
    await screen.findByRole('heading', {
      level: 1,
      name: 'Bờ hồ hay Phố nghề?',
    })
  ).toBeVisible();
  const table = screen.getByRole('table');
  expect(
    within(table).getByRole('rowheader', { name: 'Số ngày' })
  ).toBeVisible();
  expect(
    within(table).getByRole('rowheader', { name: 'Số điểm' })
  ).toBeVisible();
  expect(
    within(table).getByRole('rowheader', { name: 'Chi phí mỗi người' })
  ).toBeVisible();
  // Gin computes neither fit nor walking distance, so those rows stay out.
  expect(
    within(table).queryByRole('rowheader', { name: 'Hợp ý nhóm' })
  ).not.toBeInTheDocument();
  expect(
    within(table).queryByRole('rowheader', { name: 'Đi bộ' })
  ).not.toBeInTheDocument();
  expect(within(table).getByText('500.000đ')).toBeVisible();
  expect(within(table).getByText('420.000đ')).toBeVisible();
  expect(document.body.textContent).not.toMatch(/null|undefined|NaN/);
  expect(screen.getByRole('link', { name: 'Chi tiết Bờ hồ' })).toHaveAttribute(
    'href',
    `${base}/plans/plan-a`
  );
});
