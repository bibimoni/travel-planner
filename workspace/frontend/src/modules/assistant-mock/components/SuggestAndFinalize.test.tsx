import type { GroupRole } from '@/shared/types/domain';
import type { Plan, AssistantSuggestions } from '../types';

import { useState } from 'react';

import userEvent from '@testing-library/user-event';
import { it, expect, describe, afterEach } from 'vitest';
import { render, screen, within, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';
import { useSuggestFromSolver } from '@/modules/plans/services/plans.query';

import { SuggestDialog } from './SuggestDialog';
import { AssistantPlanResults } from './AssistantPlanResults';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}`;

const wirePlan = (id: string, title: string, status = 'suggested') => ({
  id,
  title,
  status,
  trip_id: tripId,
  total_cost_vnd: 350000,
  end_date: '2030-05-11',
  start_date: '2030-05-10',
  days: [
    {
      day: 1,
      items: [
        {
          day: 1,
          seq: 1,
          lat: 21.03,
          lon: 105.85,
          est_cost_vnd: 30000,
          place_id: 'ngoc-son',
          place_name: 'Đền Ngọc Sơn',
          arrive_at: '2030-05-10T08:00:00+07:00',
          depart_at: '2030-05-10T09:00:00+07:00',
        },
      ],
    },
  ],
});

function Itinerary({
  suggestBlocker,
  role = 'leader',
  scheduleId = null,
}: {
  role?: GroupRole;
  suggestBlocker?: string;
  scheduleId?: null | string;
}) {
  const [open, setOpen] = useState(false);
  const [result, setResult] = useState<null | AssistantSuggestions>(null);
  const suggest = useSuggestFromSolver(tripId, {
    onError: () => {},
    onResult: (plans: Plan[]) => {
      setResult({ plans, answer: '' });
      setOpen(false);
    },
  });
  return (
    <>
      <AssistantPlanResults
        result={result}
        readOnly={false}
        onPlanKept={() => {}}
        onHide={() => setResult(null)}
        suggestBlocker={suggestBlocker}
        onSuggest={() => setOpen(true)}
        trip={{
          scheduleId,
          id: tripId,
          myRole: role,
          archived: false,
          status: scheduleId ? 'not_started' : 'planning',
        }}
      />
      {open && (
        <SuggestDialog
          tripId={tripId}
          suggest={suggest}
          onAskAI={() => {}}
          onClose={() => setOpen(false)}
        />
      )}
    </>
  );
}

const show = (props: Parameters<typeof Itinerary>[0] = {}) =>
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <Itinerary {...props} />
    </QueryClientProvider>
  );

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

const declared = {
  [`GET ${base}/members`]: () => ({ data: [] }),
  [`GET ${base}/plans/history`]: () => ({ data: { runs: [] } }),
  [`GET ${base}/requirements`]: () => ({
    data: {
      members: [
        {
          user_id: 'an',
          display_name: 'An',
          status: 'confirmed',
          declaration: {
            dates: [],
            shared_fields: [],
            status: 'confirmed',
            required_place_ids: ['van-mieu'],
            preferred_place_ids: ['hoa-lo', 'van-mieu', 'ngoc-son'],
          },
        },
        // Bình keeps their places, Hồ Tây, to themselves.
        { user_id: 'binh', status: 'confirmed', display_name: 'Bình' },
      ],
    },
  }),
};
const parameters = {
  required_places: [
    { source: 'member', name: 'Văn Miếu', place_id: 'van-mieu' },
  ],
  fields: {
    days: { value: 2, source: 'trip' },
    budget_vnd: { value: 500000, source: 'member' },
    start_date: { source: 'trip', value: '2030-05-10' },
  },
  preferred_places: [
    { name: 'Hỏa Lò', source: 'member', place_id: 'hoa-lo' },
    { source: 'member', name: 'Văn Miếu', place_id: 'van-mieu' },
    { source: 'member', place_id: 'ngoc-son', name: 'Đền Ngọc Sơn' },
    { name: 'Hồ Tây', source: 'member', place_id: 'ho-tay' },
  ],
};
describe('gợi ý phương án', () => {
  it('waits until every member has confirmed their khai báo', () => {
    serveGin({
      ...declared,
      [`GET ${base}/plans`]: () => ({ data: { plans: [] } }),
    });
    show({ suggestBlocker: 'Còn 1 thành viên chưa xác nhận khai báo' });
    const button = screen.getByRole('button', { name: 'Gợi ý phương án' });
    expect(button).toBeDisabled();
    expect(button).toHaveAttribute('title', expect.stringContaining('Còn 1'));
  });

  const askTheSolver = async (user: ReturnType<typeof userEvent.setup>) => {
    await user.click(screen.getByRole('button', { name: 'Gợi ý phương án' }));
    const dialog = screen.getByRole('dialog');
    await waitFor(() =>
      expect(within(dialog).getByLabelText('Số ngày')).toHaveValue(2)
    );
    return dialog;
  };

  it('sends days, budget and places to the solver and keeps more than one of its plans', async () => {
    const kept: object[] = [];
    const keep = (id: string, title: string) => () => {
      kept.push(wirePlan(id, title, 'kept'));
      return { data: kept.at(-1) };
    };
    const { sent } = serveGin({
      ...declared,
      [`GET ${base}/plans`]: () => ({ data: { plans: kept } }),
      [`POST ${base}/plans/plan-1/keep`]: keep('plan-1', 'Bờ hồ'),
      [`POST ${base}/plans/plan-2/keep`]: keep('plan-2', 'Phố cổ'),
      [`GET ${base}/plan-parameters`]: () => ({ data: parameters }),
      [`POST ${base}/plans/suggest`]: () => ({
        data: {
          ...wirePlan('plan-1', ''),
          found: 2,
          requested: 2,
          plans: [wirePlan('plan-1', ''), wirePlan('plan-2', '')],
        },
      }),
    });
    const user = userEvent.setup();
    show();

    const dialog = await askTheSolver(user);
    // Declared for each day, asked for the whole chuyến đi.
    expect(within(dialog).getByLabelText(/^Ngân sách/)).toHaveValue(
      '1.000.000'
    );
    await user.clear(within(dialog).getByLabelText('Số ngày'));
    await user.type(within(dialog).getByLabelText('Số ngày'), '3');
    await user.clear(within(dialog).getByLabelText(/^Ngân sách/));
    await user.type(within(dialog).getByLabelText(/^Ngân sách/), '2000000');
    const places = within(dialog).getByRole('region', {
      name: 'Địa điểm trong khai báo',
    });
    // Only declared places I may read; a required one cannot be skipped.
    expect(
      within(places)
        .getAllByRole('listitem')
        .map(item => item.firstElementChild?.textContent)
    ).toEqual(['Văn Miếu', 'Hỏa Lò', 'Đền Ngọc Sơn']);
    expect(within(places).getAllByRole('combobox')).toHaveLength(2);
    await user.selectOptions(
      within(places).getByLabelText(/Hỏa Lò/),
      'Bỏ qua lần này'
    );
    await user.selectOptions(
      within(places).getByLabelText(/Đền Ngọc Sơn/),
      'Bắt buộc lần này'
    );
    await user.click(within(dialog).getByRole('button', { name: '2' }));
    await user.click(
      within(dialog).getByRole('button', { name: 'Gợi ý phương án' })
    );

    const result = await screen.findByRole('region', {
      name: 'Gợi ý cho riêng bạn',
    });
    expect(sent('POST', `${base}/plans/suggest`)).toEqual([
      {
        days: 3,
        plan_count: 2,
        avoid: ['hoa-lo'],
        budget_vnd: 2000000,
        must_visit: ['ngoc-son'],
        start_date: '2030-05-10',
      },
    ]);

    for (const n of [1, 2]) {
      await user.click(
        within(result).getAllByRole('button', { name: 'Giữ phương án' })[0]!
      );
      await user.click(screen.getByRole('button', { name: 'Giữ cho cả nhóm' }));
      await screen.findByRole('heading', { name: `Phương án đã giữ · ${n}` });
    }
    expect(screen.getByRole('link', { name: 'So sánh' })).toHaveAttribute(
      'href',
      `${base}/compare`
    );
    // Everything is kept, so the private results have nothing left to offer.
    expect(result).not.toBeInTheDocument();
  });

  it('lists my earlier suggestions, each opening onto its plans', async () => {
    serveGin({
      ...declared,
      [`GET ${base}/plans`]: () => ({ data: { plans: [] } }),
      [`GET ${base}/plans/history`]: () => ({
        data: {
          runs: [
            {
              request_id: 'run-1',
              created_at: '2030-05-01T10:00:00+07:00',
              plans: [wirePlan('plan-9', 'Lần trước')],
            },
          ],
        },
      }),
    });
    const user = userEvent.setup();
    show();

    const history = await screen.findByRole('region', {
      name: 'Lịch sử phương án đã gợi ý',
    });
    await user.click(within(history).getByText(/1 phương án/));

    expect(within(history).getByText('Lần trước')).toBeVisible();
    expect(
      within(history).getByRole('link', { name: 'Xem chi tiết' })
    ).toHaveAttribute('href', `${base}/plans/plan-9`);
  });

  it('opens what was suggested again for the group and marks the old plans', async () => {
    const stale = (plan: object) => ({ ...plan, invalidated: true });
    serveGin({
      ...declared,
      [`GET ${base}/plans`]: () => ({
        data: { plans: [stale(wirePlan('plan-9', 'Đã giữ cũ', 'kept'))] },
      }),
      [`GET ${base}/plans/history`]: () => ({
        data: {
          runs: [
            {
              for_group: true,
              request_id: 'run-2',
              created_at: '2030-05-02T10:00:00+07:00',
              plans: [wirePlan('plan-10', 'Gợi ý lại')],
            },
            {
              request_id: 'run-1',
              created_at: '2030-05-01T10:00:00+07:00',
              plans: [stale(wirePlan('plan-9', 'Đã giữ cũ', 'kept'))],
            },
          ],
        },
      }),
    });
    show();

    const history = await screen.findByRole('region', {
      name: 'Lịch sử phương án đã gợi ý',
    });
    expect(within(history).getByText(/Gợi ý lại cho cả nhóm/)).toBeVisible();
    expect(within(history).getByText('Gợi ý lại')).toBeVisible();
    expect(
      within(history).getByText(/1 phương án · Mất hiệu lực/)
    ).toBeVisible();
    expect(
      await screen.findByText('Mất hiệu lực vì nhóm đã thay đổi')
    ).toBeVisible();
    expect(
      screen.queryByRole('button', { name: 'Chốt phương án' })
    ).not.toBeInTheDocument();
  });

  it('keeps the form open with the reason when the solver finds nothing', async () => {
    serveGin({
      ...declared,
      [`GET ${base}/plans`]: () => ({ data: { plans: [] } }),
      [`GET ${base}/plan-parameters`]: () => ({ data: parameters }),
      [`POST ${base}/plans/suggest`]: () => ({
        status: 409,
        body: {
          success: false,
          code: 'NO_FEASIBLE_PLAN',
          message: 'Không lập được phương án: ngân sách quá thấp',
        },
      }),
    });
    const user = userEvent.setup();
    show();

    const dialog = await askTheSolver(user);
    await user.click(
      within(dialog).getByRole('button', { name: 'Gợi ý phương án' })
    );

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      'Không lập được phương án: ngân sách quá thấp'
    );
    expect(within(dialog).getByLabelText('Số ngày')).toHaveValue(2);
  });
});

describe('chốt', () => {
  const kept = wirePlan('plan-1', 'Bờ hồ', 'kept');

  it('names the closed places beforehand and does not offer to go on', async () => {
    const { sent } = serveGin({
      [`GET ${base}/plans`]: () => ({ data: { plans: [kept] } }),
      [`GET ${base}/plans/plan-1`]: () => ({
        data: {
          ...kept,
          invalid_places: [{ place_id: 'ngoc-son', name: 'Đền Ngọc Sơn' }],
        },
      }),
    });
    const user = userEvent.setup();
    show();

    await user.click(
      await screen.findByRole('button', { name: 'Chốt phương án' })
    );
    const dialog = screen.getByRole('alertdialog');
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      'Đền Ngọc Sơn'
    );
    expect(
      within(dialog).getByRole('button', { name: 'Chốt phương án' })
    ).toBeDisabled();
    expect(sent('POST', `${base}/plans/plan-1/finalize`)).toEqual([]);
  });

  it('sends a valid one to Gin', async () => {
    const { sent } = serveGin({
      [`GET ${base}/plans/plan-1`]: () => ({ data: kept }),
      [`GET ${base}/plans`]: () => ({ data: { plans: [kept] } }),
    });
    const user = userEvent.setup();
    show();

    await user.click(
      await screen.findByRole('button', { name: 'Chốt phương án' })
    );
    const confirm = within(screen.getByRole('alertdialog')).getByRole(
      'button',
      { name: 'Chốt phương án' }
    );
    await waitFor(() => expect(confirm).toBeEnabled());
    await user.click(confirm);
    await waitFor(() =>
      expect(sent('POST', `${base}/plans/plan-1/finalize`)).toHaveLength(1)
    );
  });

  it.each(['member', 'deputy'] as const)(
    'is not offered to a %s',
    async role => {
      serveGin({ [`GET ${base}/plans`]: () => ({ data: { plans: [kept] } }) });
      show({ role });

      await screen.findByText('Bờ hồ');
      expect(
        screen.queryByRole('button', { name: 'Chốt phương án' })
      ).not.toBeInTheDocument();
    }
  );

  it('shows everyone which one is in force', async () => {
    serveGin({
      [`GET ${base}/plans/plan-1`]: () => ({ data: kept }),
      [`GET ${base}/plans`]: () => ({ data: { plans: [kept] } }),
    });
    show({ role: 'member', scheduleId: 'plan-1' });

    const inForce = await screen.findByRole('region', {
      name: 'Lịch trình đang có hiệu lực',
    });
    expect(await within(inForce).findByText('Bờ hồ')).toBeVisible();
    expect(
      within(inForce).getByRole('link', { name: 'Xem lịch trình' })
    ).toHaveAttribute('href', `${base}/live`);
    expect(await screen.findByText('Đang có hiệu lực')).toBeVisible();
  });
});
