import type { AxiosAdapter } from 'axios';
import type { GroupRole } from '@/shared/types/domain';
import type { Plan, AssistantSuggestions } from '../types';

import { useState } from 'react';

import userEvent from '@testing-library/user-event';
import { it, vi, expect, describe, afterEach } from 'vitest';
import { render, screen, within, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';

import { SuggestDialog } from './SuggestDialog';
import { useSuggestPlans } from './useSuggestPlans';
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

type Answer = { body?: object; data?: unknown; status?: number };
type Routes = Record<string, (body: never) => Answer>;

/** Answers like Gin, by "METHOD /path". */
const serve = (routes: Routes) => {
  const adapter = vi.fn<AxiosAdapter>(async config => {
    const route = routes[`${config.method!.toUpperCase()} ${config.url}`];
    const answer = route?.(
      (config.data ? JSON.parse(config.data) : undefined) as never
    );
    const response = {
      config,
      headers: {},
      statusText: '',
      status: answer?.status ?? 200,
      data: answer?.body ?? { success: true, data: answer?.data ?? {} },
    };
    if (response.status >= 400)
      throw Object.assign(new Error('refused'), {
        config,
        response,
        isAxiosError: true,
      });
    return response;
  });
  http.defaults.adapter = adapter;
  return (route: string) =>
    adapter.mock.calls
      .map(([config]) => config)
      .filter(c => `${c.method!.toUpperCase()} ${c.url}` === route)
      .map(c => (c.data ? JSON.parse(c.data) : undefined));
};

function Itinerary({
  role = 'leader',
  scheduleId = null,
}: {
  role?: GroupRole;
  scheduleId?: null | string;
}) {
  const [open, setOpen] = useState(false);
  const [result, setResult] = useState<null | AssistantSuggestions>(null);
  const suggest = useSuggestPlans(tripId, {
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
  [`GET ${base}/requirements`]: () => ({ data: { members: [] } }),
};
const parameters = {
  fields: {
    days: { value: 2, source: 'trip' },
    budget_vnd: { value: 500000, source: 'member' },
    start_date: { source: 'trip', value: '2030-05-10' },
  },
};
const places = [
  { lat: 21, lon: 105, id: 'hoa-lo', name: 'Hỏa Lò' },
  { lat: 21, lon: 105, id: 'ngoc-son', name: 'Đền Ngọc Sơn' },
  { lat: 21, lon: 105, base: true, id: 'hotel', name: 'Khách sạn (base)' },
];

describe('gợi ý phương án', () => {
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
    const sent = serve({
      ...declared,
      'GET /map/places': () => ({ data: places }),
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
    const add = within(dialog).getByLabelText('Thêm địa điểm');
    expect(within(add).queryByText(/Khách sạn/)).not.toBeInTheDocument();
    await user.selectOptions(add, 'hoa-lo');
    await user.selectOptions(add, 'ngoc-son');
    await user.selectOptions(
      within(dialog).getByLabelText('Đến hay tránh Hỏa Lò'),
      'Tránh'
    );
    await user.click(within(dialog).getByRole('button', { name: '2' }));
    await user.click(
      within(dialog).getByRole('button', { name: 'Gợi ý phương án' })
    );

    const result = await screen.findByRole('region', {
      name: 'Gợi ý cho riêng bạn',
    });
    expect(sent(`POST ${base}/plans/suggest`)).toEqual([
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

  it('keeps the form open with the reason when the solver finds nothing', async () => {
    serve({
      ...declared,
      'GET /map/places': () => ({ data: places }),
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
    const sent = serve({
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
    expect(sent(`POST ${base}/plans/plan-1/finalize`)).toEqual([]);
  });

  it('sends a valid one to Gin', async () => {
    const sent = serve({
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
      expect(sent(`POST ${base}/plans/plan-1/finalize`)).toHaveLength(1)
    );
  });

  it.each(['member', 'deputy'] as const)(
    'is not offered to a %s',
    async role => {
      serve({ [`GET ${base}/plans`]: () => ({ data: { plans: [kept] } }) });
      show({ role });

      await screen.findByText('Bờ hồ');
      expect(
        screen.queryByRole('button', { name: 'Chốt phương án' })
      ).not.toBeInTheDocument();
    }
  );

  it('shows everyone which one is in force', async () => {
    serve({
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
