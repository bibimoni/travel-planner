import type { Trip } from '@/modules/trips/types';
import type { LiveTrip } from '@/modules/tracking/types';

import { it, vi, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within, waitFor } from '@testing-library/react';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { wireDay, wireStop, testUser } from '@/tests/fixtures';
import { StubMap, wireLeg, drawnLegs } from '@/tests/pathsStub';
import { liveKey } from '@/modules/tracking/services/tracking.query';

import { LivePage } from './LivePage';

const { nav, tripId } = vi.hoisted(() => ({
  nav: { search: '' },
  tripId: '60a74da1-56c2-4763-afcd-35b1498a3c6e',
}));
const base = `/trips/${tripId}`;

vi.mock('next/navigation', () => ({
  usePathname: () => `/trips/${tripId}/live`,
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useSearchParams: () => new URLSearchParams(nav.search),
}));
// Leaflet touches `window` on import.
vi.mock('next/dynamic', () => ({ default: () => StubMap }));

const trip: Trip = {
  id: tripId,
  members: [],
  location: '',
  coverUrl: null,
  archived: false,
  description: '',
  myRole: 'leader',
  hasUnread: false,
  keptPlanCount: 1,
  status: 'ongoing',
  confirmedCount: 0,
  scheduleId: 'plan-1',
  endDate: '2030-05-11',
  myDeclaration: 'none',
  startDate: '2030-05-10',
  name: 'Phố cổ Hà Nội mùa thu',
  lastActivityAt: '2030-05-10T00:00:00Z',
};

const adjustment = (id: string) => ({
  id,
  day: 2,
  stops: [],
  posted: true,
  reason: 'late',
  status: 'pending',
  date: '2030-05-11',
  created_at: '2030-05-10T01:00:00Z',
  changes: [{ kind: 'drop', text: 'Bỏ Đền Ngọc Sơn' }],
  author: { user_id: 'u-binh', display_name: 'Trần Bình' },
});

const wireLive = (
  adjustments: object[],
  days: object[],
  {
    today = 1,
    status = 'in_progress',
  }: { status?: string; today?: null | number } = {}
) => ({
  days,
  today,
  status,
  adjustments,
  title: 'Phố cổ',
  plan_id: 'plan-1',
  settings: { gps: false, hints: true, radius_m: 100, remind_minutes: 15 },
});

const cachedLive: LiveTrip = {
  arrived: [],
  planLabel: '',
  todayIndex: 0,
  adjustments: [],
  planId: 'plan-1',
  status: 'ongoing',
  planTitle: 'Phố cổ',
  settings: { gps: false, hints: true, radiusM: 100, remindMinutes: 15 },
  days: [
    {
      date: '2030-05-10',
      stops: [
        {
          order: 1,
          time: '08:00',
          id: '1:gallery',
          leaveTime: '09:00',
          detail: 'Nghệ thuật',
          placeName: "Gallery d'art",
        },
      ],
    },
  ],
};

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
  nav.search = '';
});

const showLive = (client = makeQueryClient()) =>
  render(
    <QueryClientProvider client={client}>
      <LivePage tripId={tripId} />
    </QueryClientProvider>
  );

const seedClient = (t = trip) => {
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], t);
  client.setQueryData(liveKey(tripId), cachedLive);
  return client;
};

it('reads /live fresh when opened on a proposal, and never calls it lost while reading', async () => {
  nav.search = '?adjustment=adj-new';
  let open!: () => void;
  const gate = new Promise<void>(resolve => {
    open = resolve;
  });
  serveGin({
    [`GET ${base}/live`]: async () => {
      await gate;
      return {
        data: wireLive(
          [adjustment('adj-new')],
          [
            wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")]),
            wireDay(2, [wireStop(2, 1, 'ngoc-son', 'Đền Ngọc Sơn')]),
          ]
        ),
      };
    },
  });

  showLive(seedClient());
  expect(await screen.findAllByText(/Gallery d'art/)).not.toHaveLength(0);
  expect(screen.queryByText(/không còn chờ áp dụng/)).not.toBeInTheDocument();

  open();
  expect(await screen.findByRole('button', { name: 'Áp dụng' })).toBeVisible();
  expect(screen.queryByText(/không còn chờ áp dụng/)).not.toBeInTheDocument();
});

it('says a proposal is gone only once the fresh list does not have it', async () => {
  nav.search = '?adjustment=adj-gone';
  let open!: () => void;
  const gate = new Promise<void>(resolve => {
    open = resolve;
  });
  serveGin({
    [`GET ${base}/live`]: async () => {
      await gate;
      return {
        data: wireLive(
          [],
          [wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")])]
        ),
      };
    },
  });

  showLive(seedClient());
  expect(await screen.findAllByText(/Gallery d'art/)).not.toHaveLength(0);
  expect(screen.queryByText(/không còn chờ áp dụng/)).not.toBeInTheDocument();

  open();
  expect(
    await screen.findByText(/Đề xuất trong liên kết này không còn chờ áp dụng/)
  ).toBeVisible();
});

it('does not call a linked proposal lost when the fresh read fails', async () => {
  nav.search = '?adjustment=adj-new';
  serveGin({
    [`GET ${base}/live`]: () => ({
      status: 500,
      body: {
        success: false,
        code: 'INTERNAL_ERROR',
        message: 'Đã có lỗi xảy ra. Bạn thử lại sau nhé.',
      },
    }),
  });

  showLive(seedClient());
  expect(await screen.findByText(/Chưa cập nhật được/)).toBeVisible();
  expect(screen.queryByText(/không còn chờ áp dụng/)).not.toBeInTheDocument();
});

it('keeps the lost note while the list is read again in the background', async () => {
  nav.search = '?adjustment=adj-gone';
  let release!: () => void;
  let reads = 0;
  serveGin({
    [`GET ${base}/live`]: async () => {
      reads += 1;
      if (reads > 1)
        await new Promise<void>(resolve => {
          release = resolve;
        });
      return {
        data: wireLive(
          [],
          [wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")])]
        ),
      };
    },
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], trip);

  showLive(client);
  expect(
    await screen.findByText(/Đề xuất trong liên kết này không còn chờ áp dụng/)
  ).toBeVisible();
  const again = client.invalidateQueries({ queryKey: liveKey(tripId) });
  await waitFor(() => expect(reads).toBe(2));
  expect(
    screen.getByText(/Đề xuất trong liên kết này không còn chờ áp dụng/)
  ).toBeVisible();
  release();
  await again;
});

it('shows the phone of every stop that has one, on every day', async () => {
  serveGin({
    [`GET ${base}/live`]: () => ({
      data: wireLive(
        [],
        [
          wireDay(1, [
            wireStop(1, 1, 'ngoc-son', 'Đền Ngọc Sơn', '024 3825 5450'),
            wireStop(1, 2, 'bat-dan', 'Phố Bát Đàn'),
          ]),
          wireDay(2, [wireStop(2, 1, 'van-mieu', 'Văn Miếu', '024 3825 9999')]),
        ],
        { today: null, status: 'not_started' }
      ),
    }),
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], { ...trip, status: 'not_started' });

  showLive(client);
  const list = await screen.findByRole('list');
  const first = within(list).getByRole('link', {
    name: 'Gọi Đền Ngọc Sơn: 024 3825 5450',
  });
  expect(first).toHaveAttribute('href', 'tel:02438255450');
  expect(
    within(list).queryByRole('link', { name: /Bát Đàn/ })
  ).not.toBeInTheDocument();

  await userEvent.setup().click(screen.getByRole('tab', { name: /Ngày 2/ }));
  expect(
    within(list).getByRole('link', { name: 'Gọi Văn Miếu: 024 3825 9999' })
  ).toHaveAttribute('href', 'tel:02438259999');
});

it('marks a stop as reached when the device gets there', async () => {
  const watchPosition = vi.fn((found: PositionCallback) => {
    found({
      coords: { accuracy: 10, latitude: 21.03, longitude: 105.85 },
    } as GeolocationPosition);
    return 1;
  });
  vi.stubGlobal('navigator', {
    ...navigator,
    geolocation: { watchPosition, clearWatch: vi.fn() },
  });
  serveGin({
    [`GET ${base}/live`]: () => ({
      data: {
        ...wireLive(
          [],
          [wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")])],
          { today: 1 }
        ),
        settings: { gps: true, hints: true, radius_m: 100, remind_minutes: 15 },
      },
    }),
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], trip);

  showLive(client);

  expect(await screen.findByText('Xong lịch hôm nay')).toBeVisible();
  vi.unstubAllGlobals();
  localStorage.clear();
});

it('draws the lịch trình in force along its chặng, by the day number', async () => {
  const route = `GET ${base}/plans/plan-1/paths`;
  serveGin({
    // Day 1 is a ngày nghỉ, so today's stops are first in the list but belong to day 2.
    [`GET ${base}/live`]: () => ({
      data: wireLive(
        [],
        [wireDay(2, [wireStop(2, 1, 'van-mieu', 'Văn Miếu')])],
        { today: 1 }
      ),
    }),
    [route]: () => ({
      data: {
        plan_id: 'plan-1',
        days: [
          { day: 1, legs: [] },
          { day: 2, legs: [wireLeg(21.002)] },
        ],
      },
    }),
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], trip);

  showLive(client);

  await vi.waitFor(() =>
    expect(drawnLegs()?.[0]?.path[0]).toEqual([21.002, 105.8])
  );
  expect(screen.queryByText(/chỉ minh hoạ thứ tự đi/)).not.toBeInTheDocument();
});

it('keeps the running map and says its lines are straight without paths', async () => {
  serveGin({
    [`GET ${base}/live`]: () => ({
      data: wireLive(
        [],
        [wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")])],
        { today: 1 }
      ),
    }),
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], trip);

  showLive(client);

  expect(await screen.findByText(/chỉ minh hoạ thứ tự đi/)).toBeVisible();
  expect(drawnLegs()).toBeUndefined();
});
