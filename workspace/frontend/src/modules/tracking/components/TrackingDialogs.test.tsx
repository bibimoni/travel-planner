import { it, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { wireDay, wireStop, testUser } from '@/tests/fixtures';
import { useLiveTrip } from '@/modules/tracking/services/tracking.query';

import { ReportDialog } from './TrackingDialogs';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}`;

const liveWire = (planId: string) => ({
  today: 1,
  title: 'Phố cổ',
  plan_id: planId,
  adjustments: [],
  status: 'in_progress',
  settings: { gps: false, hints: true, radius_m: 100, remind_minutes: 15 },
  days: [
    wireDay(1, [wireStop(1, 1, 'gallery', "Gallery d'art")]),
    wireDay(2, [wireStop(2, 1, 'ngoc-son', 'Đền Ngọc Sơn')]),
  ],
});

/** The dialog opens from /live, so it gets its plan id and stops the way LivePage passes them. */
function FromLive({ tripId }: { tripId: string }) {
  const live = useLiveTrip(tripId);
  const d = live.data;
  if (!d) return null;
  const stops = d.days.flatMap((x, i) =>
    x.stops.map(item => ({
      stop: item,
      label: `${i === d.todayIndex ? 'Hôm nay' : `Ngày ${i + 1}`} · ${item.time} · ${item.placeName}`,
    }))
  );
  return (
    <ReportDialog
      open
      stops={stops}
      tripId={tripId}
      planId={d.planId}
      onOpenChange={() => {}}
      currentStopId={stops[0]?.stop.id}
    />
  );
}

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

it('reads the new lịch trình after ITINERARY_CHANGED, so the open dialog works on retry', async () => {
  let liveReads = 0;
  const { sent } = serveGin({
    [`GET ${base}/live`]: () => {
      liveReads += 1;
      return { data: liveWire(liveReads === 1 ? 'plan-1' : 'plan-2') };
    },
    [`QUERY ${base}/adjustments/alternatives`]: body => {
      const { plan_id } = body as { plan_id: string };
      if (plan_id === 'plan-1')
        return {
          status: 409,
          body: {
            success: false,
            code: 'ITINERARY_CHANGED',
            message:
              'Lịch trình vừa thay đổi. Hãy xem lại các phương án điều chỉnh.',
          },
        };
      return {
        data: {
          plan_id: 'plan-2',
          alternatives: [
            {
              day: 2,
              seq: 1,
              kind: 'drop',
              revision: 'rev-1',
              cost_delta_vnd: 0,
              place_id: 'ngoc-son',
              summary: 'Bỏ Đền Ngọc Sơn',
              stops: [wireStop(2, 2, 'bat-dan', 'Phố Bát Đàn')],
              changes: [{ kind: 'drop', text: 'Bỏ Đền Ngọc Sơn' }],
            },
          ],
        },
      };
    },
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);

  render(
    <QueryClientProvider client={client}>
      <FromLive tripId={tripId} />
    </QueryClientProvider>
  );

  const user = userEvent.setup();
  await user.click(
    await screen.findByRole('button', { name: 'Tìm phương án thay thế' })
  );
  expect(
    await screen.findByText(
      'Lịch trình vừa thay đổi. Hãy xem lại các phương án điều chỉnh.'
    )
  ).toBeVisible();
  await waitFor(() => expect(liveReads).toBe(2));

  await user.click(
    screen.getByRole('button', { name: 'Tìm phương án thay thế' })
  );
  expect(await screen.findByText('Bỏ Đền Ngọc Sơn')).toBeVisible();
  expect(
    sent('QUERY', `${base}/adjustments/alternatives`).map(
      body => (body as { plan_id: string }).plan_id
    )
  ).toEqual(['plan-1', 'plan-2']);
});

it('lets the Trưởng nhóm send the smallest change after a member left (UC-08-0003 1.2)', async () => {
  const { sent } = serveGin({
    [`GET ${base}/live`]: () => ({ data: liveWire('plan-1') }),
    [`POST ${base}/adjustments`]: () => ({
      status: 201,
      data: { posted: true },
    }),
    [`QUERY ${base}/adjustments/alternatives`]: () => ({
      data: {
        plan_id: 'plan-1',
        alternatives: [
          {
            day: 1,
            seq: 1,
            stops: [],
            kind: 'refit',
            revision: 'rev-1',
            cost_delta_vnd: -90000,
            summary: "Bỏ Gallery d'art, Đền Ngọc Sơn",
            changes: [
              { kind: 'drop', text: "Bỏ Gallery d'art" },
              { kind: 'drop', text: 'Bỏ Đền Ngọc Sơn' },
            ],
          },
        ],
      },
    }),
  });
  const client = makeQueryClient();
  client.setQueryData(['auth', 'me'], testUser);
  render(
    <QueryClientProvider client={client}>
      <ReportDialog
        open
        canRefit
        stops={[]}
        planId='plan-1'
        tripId={tripId}
        onOpenChange={() => {}}
      />
    </QueryClientProvider>
  );

  const user = userEvent.setup();
  await user.click(
    screen.getByRole('button', {
      name: 'Có người rời nhóm: tìm thay đổi ít nhất',
    })
  );
  expect(
    await screen.findByText("Bỏ Gallery d'art, Đền Ngọc Sơn")
  ).toBeVisible();
  await user.click(
    screen.getByRole('button', { name: 'Gửi đề xuất cho nhóm' })
  );
  expect(await screen.findByText('Đã gửi đề xuất cho nhóm')).toBeVisible();

  expect(sent('QUERY', `${base}/adjustments/alternatives`)).toEqual([
    { refit: true, plan_id: 'plan-1' },
  ]);
  expect(sent('POST', `${base}/adjustments`)).toEqual([
    expect.objectContaining({
      kind: 'refit',
      reason: 'other',
      revision: 'rev-1',
    }),
  ]);
});
