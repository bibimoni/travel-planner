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
  vi.useRealTimers();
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

/** Day 1 at 09:30: the first stop is over, the second is still ahead. */
const halfway = (adjustments: object[] = []) =>
  wireLive(adjustments, [
    wireDay(1, [
      wireStop(1, 1, 'gallery', "Gallery d'art"),
      {
        ...wireStop(1, 2, 'bat-dan', 'Phố Bát Đàn'),
        arrive_at: '2030-05-10T10:00:00+07:00',
        depart_at: '2030-05-10T11:00:00+07:00',
      },
    ]),
  ]);

const showHalfway = (role: Trip['myRole'], adjustments: object[] = []) => {
  vi.useFakeTimers({
    toFake: ['Date'],
    now: new Date('2030-05-10T09:30:00+07:00'),
  });
  serveGin({
    [`GET ${base}/live`]: () => ({ data: halfway(adjustments) }),
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  client.setQueryData(['trips', tripId], { ...trip, myRole: role });
  showLive(client);
};

const swapped = {
  ...adjustment('adj-1'),
  day: 1,
  reason: 'weather',
  date: '2030-05-10',
  stops: [
    wireStop(1, 1, 'gallery', "Gallery d'art"),
    {
      ...wireStop(1, 2, 'bao-tang', 'Bảo tàng Phụ nữ'),
      est_cost_vnd: 40_000,
      arrive_at: '2030-05-10T10:15:00+07:00',
    },
  ],
};

it('greys a passed stop without striking it through', async () => {
  showHalfway('member');
  const day = await screen.findByRole('region', { name: 'Lịch trong ngày' });
  const passed = within(day).getByText("Gallery d'art");
  expect(passed).toHaveClass('text-muted-foreground');
  expect(passed).not.toHaveClass('line-through');
  expect(within(day).getByText('Đã qua')).toBeVisible();
});

it('shows Trưởng nhóm what a proposal changes, with no way to refuse it', async () => {
  showHalfway('leader', [swapped]);
  const card = await screen.findByRole('article');
  expect(
    within(card).getByRole('heading', {
      name: 'Trời mưa: đổi Phố Bát Đàn sang Bảo tàng Phụ nữ',
    })
  ).toBeVisible();
  expect(within(card).getByText('Phố Bát Đàn')).toHaveClass('line-through');
  expect(within(card).getByText('Bảo tàng Phụ nữ')).toBeVisible();
  expect(within(card).getByText(/\+40.000đ/)).toBeVisible();
  expect(screen.getByText('Có đề xuất thay đổi')).toBeVisible();

  await userEvent
    .setup()
    .click(within(card).getByRole('button', { name: 'Để sau' }));
  // Put aside, not refused: it is still waiting.
  expect(within(card).getByText('Chờ áp dụng')).toBeVisible();
  expect(
    within(card).getByRole('button', { name: 'Xem lại đề xuất' })
  ).toBeVisible();
});

it('lets only Trưởng nhóm apply a proposal', async () => {
  showHalfway('member', [swapped]);
  const card = await screen.findByRole('article');
  expect(within(card).getByText(/Đang chờ Trưởng nhóm áp dụng/)).toBeVisible();
  expect(within(card).queryByRole('button')).not.toBeInTheDocument();
});

it('greys every stop of a day that is already behind', async () => {
  serveGin({
    [`GET ${base}/live`]: () => ({
      data: wireLive(
        [],
        [
          wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")]),
          wireDay(2, [wireStop(2, 1, 'ngoc-son', 'Đền Ngọc Sơn')]),
        ],
        { today: 2 }
      ),
    }),
  });
  showLive(seedClient());
  await userEvent
    .setup()
    .click(await screen.findByRole('tab', { name: 'Ngày 1' }));
  const day = screen.getByRole('region', { name: 'Lịch trong ngày' });
  expect(within(day).getByText("Gallery d'art")).toHaveClass(
    'text-muted-foreground'
  );
  expect(within(day).getByText('Đã qua')).toBeVisible();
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
