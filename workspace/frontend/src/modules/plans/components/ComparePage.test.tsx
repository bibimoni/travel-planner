import { it, vi, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { StubMap, wireLeg, drawnRoutes } from '@/tests/pathsStub';

import { ComparePage } from './ComparePage';

vi.mock('next/dynamic', () => ({ default: () => StubMap }));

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
  cost_per_person_vnd: total,
  fits: [
    {
      total: 4,
      user_id: 'u-an',
      display_name: 'Nguyễn An',
      met: id === 'plan-a' ? 3 : 1,
    },
    { met: 0, total: 0, user_id: 'u-binh', display_name: 'Trần Bình' },
  ],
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
  // Gin computes neither fit for the whole nhóm nor walking distance, so those rows stay out.
  expect(
    within(table).queryByRole('rowheader', { name: 'Hợp ý nhóm' })
  ).not.toBeInTheDocument();
  expect(
    within(table).queryByRole('rowheader', { name: 'Đi bộ' })
  ).not.toBeInTheDocument();
  expect(within(table).getByText('500.000đ')).toBeVisible();
  expect(within(table).getByText('420.000đ')).toBeVisible();
  expect(document.body.textContent).not.toMatch(/null|undefined|NaN/);
  const fit = within(table).getByRole('row', { name: /Hợp ý Nguyễn An/ });
  expect(fit).toHaveTextContent('75%');
  expect(fit).toHaveTextContent('25%');
  expect(within(table).queryByText(/Trần Bình/)).not.toBeInTheDocument();
  // Day by day: a place only one side visits is marked; the shared one is not.
  const days = screen.getByRole('region', { name: 'So sánh từng ngày' });
  expect(within(days).getByText('Chỉ có ở A')).toBeVisible();
  expect(within(days).getByText('Chỉ có ở B')).toBeVisible();
  await userEvent.click(within(days).getByRole('tab', { name: 'Ngày 2' }));
  expect(within(days).queryByText(/Chỉ có ở/)).not.toBeInTheDocument();
  expect(screen.getByRole('link', { name: 'Chi tiết Bờ hồ' })).toHaveAttribute(
    'href',
    `${base}/plans/plan-a`
  );
});

it('matches days by number and marks only places the other plan never visits', async () => {
  // A: Ngọc Sơn on day 1, nothing on day 2, Văn Miếu on day 3. B: Bát Đàn on day 1, Văn Miếu on day 2.
  const planA = wirePlan('plan-a', 'Bờ hồ', 500000);
  planA.end_date = '2030-05-12';
  planA.days[1]!.day = 3;
  serveGin({
    [`GET ${base}/plans/plan-a`]: () => ({ data: planA }),
    [`GET ${base}/plans/plan-b`]: () => ({
      data: wirePlan('plan-b', 'Phố nghề', 420000),
    }),
    [`GET ${base}/plans`]: () => ({
      data: { plans: [planA, wirePlan('plan-b', 'Phố nghề', 420000)] },
    }),
  });
  render(
    <QueryClientProvider client={makeQueryClient()}>
      <ComparePage tripId={tripId} />
    </QueryClientProvider>
  );

  const days = await screen.findByRole('region', { name: 'So sánh từng ngày' });
  await userEvent.click(within(days).getByRole('tab', { name: 'Ngày 2' }));
  expect(within(days).getByText(/Không có điểm nào/)).toBeVisible();
  expect(within(days).getByText(/Văn Miếu/)).toBeVisible();
  expect(within(days).queryByText(/Chỉ có ở/)).not.toBeInTheDocument();
  await userEvent.click(within(days).getByRole('tab', { name: 'Ngày 3' }));
  expect(within(days).getByText('Không có ngày tương ứng')).toBeVisible();
  expect(within(days).getByText(/Văn Miếu/)).toBeVisible();
});

it('draws both phương án along the chặng of the chosen day number', async () => {
  // A's paths come out of order: days are found by number, not by position.
  const plans = [
    wirePlan('plan-a', 'Bờ hồ', 500000),
    wirePlan('plan-b', 'Phố nghề', 420000),
  ];
  const paths = (days: object[]) => () => ({ data: { days } });
  serveGin({
    [`GET ${base}/plans`]: () => ({ data: { plans } }),
    [`GET ${base}/plans/plan-a`]: () => ({ data: plans[0] }),
    [`GET ${base}/plans/plan-b`]: () => ({ data: plans[1] }),
    [`GET ${base}/plans/plan-a/paths`]: paths([
      { day: 2, legs: [wireLeg(21.002)] },
      { day: 1, legs: [wireLeg(21.001)] },
    ]),
    [`GET ${base}/plans/plan-b/paths`]: paths([
      { day: 1, legs: [wireLeg(22.001)] },
      { day: 2, legs: [wireLeg(22.002, true)] },
    ]),
  });
  render(
    <QueryClientProvider client={makeQueryClient()}>
      <ComparePage tripId={tripId} />
    </QueryClientProvider>
  );
  const days = await screen.findByRole('region', { name: 'So sánh từng ngày' });
  const starts = () => drawnRoutes().map(r => r.legs?.[0]?.path[0]?.[0]);
  const caption = /chỉ minh hoạ thứ tự đi/;

  await vi.waitFor(() => expect(starts()).toEqual([21.001, 22.001]));
  expect(within(days).queryByText(caption)).not.toBeInTheDocument();
  expect(within(days).getByText(/B là nét đứt/)).toBeVisible();

  await userEvent.click(within(days).getByRole('tab', { name: 'Ngày 2' }));
  expect(starts()).toEqual([21.002, 22.002]);
  expect(within(days).getByText(caption)).toBeVisible();
});

it('says the comparison lines are straight when the paths cannot be read', async () => {
  const plans = [
    wirePlan('plan-a', 'Bờ hồ', 500000),
    wirePlan('plan-b', 'Phố nghề', 420000),
  ];
  serveGin({
    [`GET ${base}/plans`]: () => ({ data: { plans } }),
    [`GET ${base}/plans/plan-a`]: () => ({ data: plans[0] }),
    [`GET ${base}/plans/plan-b`]: () => ({ data: plans[1] }),
  });
  render(
    <QueryClientProvider client={makeQueryClient()}>
      <ComparePage tripId={tripId} />
    </QueryClientProvider>
  );
  const days = await screen.findByRole('region', { name: 'So sánh từng ngày' });
  expect(drawnRoutes().map(r => r.legs)).toEqual([undefined, undefined]);
  expect(within(days).getByText(/chỉ minh hoạ thứ tự đi/)).toBeVisible();
});
