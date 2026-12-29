import type { Plan, SystemRequest } from '../types';
import type { AssistantRunHandlers } from '../services/assistant.runner';

import userEvent from '@testing-library/user-event';
import { it, vi, expect, describe, beforeEach } from 'vitest';
import { act, render, screen, within, waitFor } from '@testing-library/react';

import { AssistantMockPage } from './AssistantMockPage';
import { assistantApi } from '../services/assistant.api';
import { runAssistantRequest } from '../services/assistant.runner';

vi.mock('../services/assistant.api', () => ({
  assistantApi: {
    keep: vi.fn(),
    cancel: vi.fn(),
    getPlan: vi.fn(),
    suggest: vi.fn(),
    requests: vi.fn(),
    keptPlans: vi.fn(),
    createTrip: vi.fn(),
    planParameters: vi.fn(),
  },
}));

vi.mock('../services/assistant.runner', () => ({
  runAssistantRequest: vi.fn(),
}));

const signedIn = vi.hoisted(() => ({ token: null as null | string }));

vi.mock('@/shared/lib/session', async importActual => ({
  ...(await importActual<object>()),
  getAccessToken: () => signedIn.token,
}));

vi.mock('@/shared/lib/api', async importActual => ({
  ...(await importActual<object>()),
  refreshSession: vi.fn(async () => {
    if (!signedIn.token) throw new Error('no session');
    signedIn.token = 'fresh-session-token';
  }),
}));

const plan: Plan = {
  id: 'plan-1',
  tripId: 'trip-1',
  status: 'suggested',
  totalCostVnd: 850000,
  endDate: '2026-12-21',
  startDate: '2026-12-20',
  title: 'Phương án Hoàn Kiếm',
  days: [
    {
      day: 1,
      items: [
        {
          day: 1,
          seq: 1,
          lat: 21.0285,
          lon: 105.8522,
          estCostVnd: 30000,
          placeId: 'place-1',
          category: 'culture',
          placeName: 'Đền Ngọc Sơn',
          arriveAt: '2026-12-20T08:15:00+07:00',
          departAt: '2026-12-20T09:15:00+07:00',
        },
      ],
    },
  ],
};

const keptPlan: Plan = {
  ...plan,
  status: 'kept',
  id: 'plan-kept',
  keptByName: 'Minh',
  title: 'Lịch nhóm đã giữ',
};

const failedRequest: SystemRequest = {
  status: 'failed',
  id: 'request-failed',
  body: 'Câu hỏi đã lỗi',
  createdAt: '2026-12-20T08:00:00+07:00',
  result: { error: 'hết thời gian chờ' },
};

const pendingRequest = {
  ...failedRequest,
  id: 'request-question',
  body: 'Lên lịch giúp mình',
  status: 'completed' as const,
  result: { pendingQuestion: 'question-all' },
  toolCalls: [
    {
      status: 'completed',
      toolName: 'ask_user',
      toolCallId: 'question-all',
      args: {
        reason: 'Cần thêm thông tin',
        questions: [
          { id: 'note', type: 'text', required: true, prompt: 'Ghi chú' },
          { min: 1, max: 7, id: 'days', type: 'integer', prompt: 'Số ngày' },
          { min: 1, type: 'vnd', id: 'budget', prompt: 'Ngân sách' },
          { id: 'date', type: 'date', prompt: 'Ngày đi' },
          { id: 'time', type: 'time', prompt: 'Giờ đi' },
          {
            id: 'relax',
            type: 'choice',
            prompt: 'Nới điều kiện',
            options: [
              { value: 'raise', label: 'Tăng ngân sách' },
              { value: 'drop', label: 'Bỏ địa điểm' },
            ],
          },
          {
            id: 'avoid',
            type: 'multi_choice',
            prompt: 'Tránh hoạt động',
            options: [
              { value: 'a', label: 'Hoạt động A' },
              { value: 'b', label: 'Hoạt động B' },
            ],
          },
          { id: 'ok', type: 'confirm', prompt: 'Đồng ý?' },
          { id: 'place', type: 'place', prompt: 'Địa điểm' },
        ],
      },
    },
  ],
} satisfies SystemRequest;

const mockedApi = vi.mocked(assistantApi);
const mockedRun = vi.mocked(runAssistantRequest);

beforeEach(() => {
  vi.clearAllMocks();
  mockedApi.requests.mockResolvedValue({
    page: 1,
    pageSize: 50,
    requests: [],
  });
  mockedApi.keptPlans.mockResolvedValue({ plans: [] });
  mockedApi.planParameters.mockResolvedValue({} as never);
  mockedApi.cancel.mockResolvedValue(failedRequest);
  mockedApi.getPlan.mockResolvedValue(plan);
  mockedApi.keep.mockResolvedValue({ ...plan, status: 'kept' });
  mockedApi.suggest.mockResolvedValue(plan);
});

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>(done => {
    resolve = done;
  });
  return { promise, resolve };
}

async function connect(user: ReturnType<typeof userEvent.setup>) {
  await user.type(
    screen.getByLabelText('Gin access token (chỉ dev)'),
    'test-token'
  );
  await user.click(screen.getByRole('button', { name: 'Mở chuyến đi' }));
}

function pendingRun(handlers: AssistantRunHandlers) {
  const done = deferred<unknown>();
  const abortRun = vi.fn();
  mockedRun.mockImplementationOnce((_tripId, _options, callbacks) => {
    Object.assign(handlers, callbacks);
    return { agent: { abortRun }, finished: done.promise } as never;
  });
  return { done, abortRun };
}

describe('AssistantMockPage', () => {
  it('uses the app session when no token is pasted and renews it before each run', async () => {
    signedIn.token = 'session-token';
    const user = userEvent.setup();
    pendingRun({} as AssistantRunHandlers);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await user.click(screen.getByRole('button', { name: 'Mở chuyến đi' }));

    expect(mockedApi.requests).toHaveBeenCalledWith('trip-1', 'session-token');

    await user.type(screen.getByLabelText('Yêu cầu riêng tư'), 'Đi đâu?');
    await user.click(screen.getByRole('button', { name: 'Gửi yêu cầu' }));

    await waitFor(() =>
      expect(mockedRun).toHaveBeenCalledWith(
        'trip-1',
        { text: 'Đi đâu?', accessToken: 'fresh-session-token' },
        expect.any(Object)
      )
    );
    signedIn.token = null;
  });

  it('creates a trip when the trip ID is left empty', async () => {
    signedIn.token = 'session-token';
    mockedApi.createTrip.mockResolvedValue({ id: 'trip-new' });
    const user = userEvent.setup();
    render(<AssistantMockPage />);
    await user.click(screen.getByRole('button', { name: 'Mở chuyến đi' }));

    await waitFor(() =>
      expect(mockedApi.requests).toHaveBeenCalledWith(
        'trip-new',
        'session-token'
      )
    );
    expect(screen.getByLabelText('Trip ID (UUID)')).toHaveValue('trip-new');
    signedIn.token = null;
  });

  it('asks to sign in instead of redirecting when there is no session or token', async () => {
    signedIn.token = null;
    const user = userEvent.setup();
    render(<AssistantMockPage initialTripId='trip-1' />);
    await user.click(screen.getByRole('button', { name: 'Mở chuyến đi' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Chưa đăng nhập'
    );
    expect(mockedApi.requests).not.toHaveBeenCalled();
  });

  it('sends, streams and cancels without surfacing the expected abort error', async () => {
    const user = userEvent.setup();
    const handlers = {} as AssistantRunHandlers;
    const { abortRun } = pendingRun(handlers);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);

    await user.type(
      screen.getByLabelText('Yêu cầu riêng tư'),
      'Hoàn Kiếm có gì đẹp?'
    );
    await user.click(screen.getByRole('button', { name: 'Gửi yêu cầu' }));

    expect(mockedRun).toHaveBeenCalledWith(
      'trip-1',
      { accessToken: 'test-token', text: 'Hoàn Kiếm có gì đẹp?' },
      expect.any(Object)
    );
    act(() => {
      handlers.onRunStarted('request-live');
      handlers.onStage('Đang suy nghĩ');
      handlers.onAnswer('Hoàn Kiếm rất đẹp.');
    });
    expect(screen.getByText('Đang suy nghĩ')).toBeInTheDocument();
    expect(screen.getByText('Hoàn Kiếm rất đẹp.')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Hủy yêu cầu' }));

    expect(mockedApi.cancel).toHaveBeenCalledWith(
      'trip-1',
      'request-live',
      'test-token'
    );
    expect(abortRun).toHaveBeenCalled();
    expect(mockedApi.requests).toHaveBeenCalledTimes(2);

    act(() => handlers.onError?.('BodyStreamBuffer was aborted'));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('surfaces a real run failure outside cancellation', async () => {
    const user = userEvent.setup();
    const handlers = {} as AssistantRunHandlers;
    const { done } = pendingRun(handlers);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);
    await user.type(screen.getByLabelText('Yêu cầu riêng tư'), 'Câu hỏi thật');
    await user.click(screen.getByRole('button', { name: 'Gửi yêu cầu' }));

    act(() => handlers.onError?.('Mô hình không phản hồi'));
    expect(screen.getByRole('alert')).toHaveTextContent(
      'Mô hình không phản hồi'
    );
    await act(async () => done.resolve(undefined));
  });

  it('retries a failed item in the signed-in user own history', async () => {
    const user = userEvent.setup();
    mockedApi.requests.mockResolvedValue({
      page: 1,
      pageSize: 50,
      requests: [failedRequest],
    });
    const handlers = {} as AssistantRunHandlers;
    const { done } = pendingRun(handlers);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);

    expect(await screen.findByText('Câu hỏi đã lỗi')).toBeInTheDocument();
    expect(screen.getByText('hết thời gian chờ')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Thử lại' }));

    expect(mockedRun).toHaveBeenCalledWith(
      'trip-1',
      { accessToken: 'test-token', retryOf: 'request-failed' },
      expect.any(Object)
    );
    await act(async () => done.resolve(undefined));
    await waitFor(() => expect(mockedApi.requests).toHaveBeenCalledTimes(2));
  });

  it('loads an AI tool plan and refreshes history when the run finishes', async () => {
    const user = userEvent.setup();
    const handlers = {} as AssistantRunHandlers;
    const { done } = pendingRun(handlers);
    mockedApi.requests
      .mockResolvedValueOnce({ page: 1, pageSize: 50, requests: [] })
      .mockResolvedValue({
        page: 1,
        pageSize: 50,
        requests: [
          {
            ...failedRequest,
            result: undefined,
            status: 'completed',
            id: 'request-complete',
            body: 'Gợi ý lịch trình',
            answer: 'Đã có phương án.',
          },
        ],
      });
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);
    await user.type(
      screen.getByLabelText('Yêu cầu riêng tư'),
      'Gợi ý lịch trình'
    );
    await user.click(screen.getByRole('button', { name: 'Gửi yêu cầu' }));

    act(() => {
      handlers.onRunStarted('request-complete');
      handlers.onPlan('plan-1');
    });
    expect(mockedApi.getPlan).toHaveBeenCalledWith(
      'trip-1',
      'plan-1',
      'test-token'
    );
    expect(
      await screen.findByRole('heading', {
        level: 3,
        name: 'Phương án Hoàn Kiếm',
      })
    ).toBeInTheDocument();

    await act(async () => done.resolve(undefined));
    expect(await screen.findByText('Đã có phương án.')).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('shows who kept each plan and opens the full kept plan', async () => {
    const user = userEvent.setup();
    mockedApi.keptPlans.mockResolvedValue({ plans: [keptPlan] });
    mockedApi.getPlan.mockResolvedValue(keptPlan);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);

    expect(
      await screen.findByText('850.000đ · Giữ bởi Minh')
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Xem' }));

    expect(mockedApi.getPlan).toHaveBeenCalledWith(
      'trip-1',
      'plan-kept',
      'test-token'
    );
    expect(
      await screen.findByRole('heading', {
        level: 3,
        name: 'Lịch nhóm đã giữ',
      })
    ).toBeInTheDocument();
    expect(screen.getByText('Đã giữ')).toBeInTheDocument();
  });

  it('shows a keep failure and re-enables Giữ without an unhandled rejection', async () => {
    const user = userEvent.setup();
    mockedApi.keep.mockRejectedValue(new Error('Phương án đã được giữ.'));
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);
    await user.click(screen.getByRole('button', { name: 'Gợi ý phương án' }));
    await user.click(
      await screen.findByRole('button', { name: 'Giữ phương án' })
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Phương án đã được giữ.'
    );
    expect(screen.getByRole('button', { name: 'Giữ phương án' })).toBeEnabled();
  });

  it('reloads, renders and submits every ask_user question type', async () => {
    const user = userEvent.setup();
    mockedApi.requests.mockResolvedValue({
      page: 1,
      pageSize: 50,
      requests: [pendingRequest],
    });
    const handlers = {} as AssistantRunHandlers;
    const { done } = pendingRun(handlers);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);

    expect(await screen.findByText('Cần thêm thông tin')).toBeInTheDocument();
    const form = within(
      await screen.findByRole('form', { name: 'Câu hỏi của trợ lý' })
    );
    expect(form.getByLabelText('Số ngày')).toHaveAttribute('type', 'number');
    expect(form.getByLabelText('Ngân sách')).toHaveAttribute('type', 'number');
    expect(form.getByLabelText('Ngày đi')).toHaveAttribute('type', 'date');
    expect(form.getByLabelText('Giờ đi')).toHaveAttribute('type', 'time');
    await user.type(form.getByLabelText('Ghi chú'), 'Ăn chay');
    await user.type(form.getByLabelText('Số ngày'), '2');
    await user.type(form.getByLabelText('Ngân sách'), '2000000');
    await user.type(form.getByLabelText('Ngày đi'), '2026-12-20');
    await user.type(form.getByLabelText('Giờ đi'), '08:30');
    await user.click(form.getByRole('radio', { name: 'Bỏ địa điểm' }));
    await user.click(form.getByRole('checkbox', { name: 'Hoạt động A' }));
    await user.click(form.getByRole('checkbox', { name: 'Hoạt động B' }));
    await user.click(form.getByRole('checkbox', { name: 'Đồng ý?' }));
    await user.type(form.getByLabelText('Địa điểm'), 'Hồ Hoàn Kiếm');
    await user.click(form.getByRole('button', { name: 'Gửi câu trả lời' }));

    expect(mockedRun).toHaveBeenCalledWith(
      'trip-1',
      {
        accessToken: 'test-token',
        answer: {
          toolCallId: 'question-all',
          answers: {
            days: 2,
            ok: true,
            time: '08:30',
            relax: 'drop',
            note: 'Ăn chay',
            budget: 2000000,
            avoid: ['a', 'b'],
            date: '2026-12-20',
            place: 'Hồ Hoàn Kiếm',
          },
        },
      },
      expect.any(Object)
    );
    act(() => handlers.onError?.('Câu trả lời chưa hợp lệ'));
    expect(screen.getByRole('alert')).toHaveTextContent(
      'Câu trả lời chưa hợp lệ'
    );
    expect(form.getByLabelText('Ngân sách')).toHaveValue(2000000);
    await act(async () => done.resolve(undefined));
    expect(
      screen.getByRole('form', { name: 'Câu hỏi của trợ lý' })
    ).toBeInTheDocument();
  });

  it('shows current parameters and a prefilled review without internal effect fields', async () => {
    const user = userEvent.setup();
    mockedApi.planParameters.mockResolvedValue({
      conflicts: [],
      missingFields: [],
      requiredPlaces: [],
      status: 'needs_review',
      warnings: [{ text: 'Tác động từ ghi chú của Ngọc cần được xem lại.' }],
      preferredPlaces: [
        {
          name: 'Mural',
          placeId: 'place-mural',
          source: 'member_requirement',
        },
      ],
      unapplied: [
        {
          quote: 'muốn không gian thiền',
          text: 'Chưa áp dụng được ghi chú về không gian thiền.',
        },
      ],
      fields: {
        days: { value: 2, source: 'user' },
        plan_count: { value: 1, source: 'default' },
        start_date: { source: 'user', value: '2026-12-20' },
        budget_vnd: { value: 900000, source: 'member_requirement' },
      },
      members: [
        {
          notes: [],
          name: 'Ngọc',
          role: 'leader',
          userId: 'member-1',
          source: 'member_requirement',
          declarationStatus: 'confirmed',
          fields: {
            travel_pace: { value: 'relaxed', source: 'member_requirement' },
          },
        },
      ],
      conditions: [
        {
          memberName: 'Ngọc',
          source: 'inferred',
          memberId: 'member-1',
          label: 'Đau gối và sợ nóng',
          quote: 'đau gối, chịu nóng kém',
          effects: [
            {
              value: 0.7,
              level: 'nhẹ',
              kind: 'fatigue_scale',
              text: 'Nên đi lại và tham quan với cường độ nhẹ nhàng hơn.',
            },
          ],
        },
      ],
    });
    mockedApi.requests.mockResolvedValue({
      page: 1,
      pageSize: 50,
      requests: [
        {
          ...pendingRequest,
          toolCalls: [
            {
              status: 'completed',
              toolName: 'ask_user',
              toolCallId: 'question-all',
              args: {
                kind: 'plan_parameters',
                reason: 'Kiểm tra tham số trước khi gợi ý',
                conflicts: [
                  { text: 'Rose vừa là địa điểm bắt buộc vừa bị loại.' },
                ],
                warnings: [
                  { text: 'Mức tác động cần được xem lại trước khi giải.' },
                ],
                unapplied: [
                  {
                    quote: 'muốn không gian thiền',
                    text: 'Chưa áp dụng được ghi chú về không gian thiền.',
                  },
                ],
                places: [
                  {
                    name: 'Mural',
                    preferred: true,
                    placeId: 'place-mural',
                    source: 'member_requirement',
                    sourceLabel: 'Yêu cầu của chuyến đi',
                  },
                ],
                questions: [
                  {
                    value: 2,
                    id: 'days',
                    required: true,
                    source: 'user',
                    type: 'integer',
                    prompt: 'Số ngày',
                    sourceLabel: 'Tôi vừa nói',
                  },
                  {
                    value: 1,
                    required: true,
                    type: 'integer',
                    id: 'plan_count',
                    source: 'default',
                    prompt: 'Số phương án',
                    sourceLabel: 'Mặc định',
                  },
                  {
                    value: 'nhẹ',
                    type: 'choice',
                    required: true,
                    source: 'inferred',
                    sourceLabel: 'Suy ra từ ghi chú',
                    id: 'inferred.members.0.conditions.0.effects.0.level',
                    prompt:
                      'Ngọc — Nên đi lại nhẹ nhàng hơn. Tình trạng: “đau gối, chịu nóng kém”.',
                    options: [
                      { value: 'nhẹ', label: 'Nhẹ' },
                      { value: 'vừa', label: 'Vừa' },
                      { value: 'nặng', label: 'Nặng' },
                    ],
                  },
                  {
                    type: 'date',
                    id: 'end_date',
                    source: 'trip',
                    readOnly: true,
                    value: '2026-12-21',
                    prompt: 'Ngày kết thúc',
                    sourceLabel: 'Chuyến đi',
                  },
                ],
              },
            },
          ],
        } as SystemRequest,
      ],
    });
    const handlers = {} as AssistantRunHandlers;
    const { done } = pendingRun(handlers);
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);

    const current = await screen.findByRole('region', {
      name: 'Tham số gợi ý hiện tại',
    });
    expect(current).toHaveTextContent('Ngọc');
    expect(current).not.toHaveTextContent('Yêu cầu của chuyến đi');
    expect(current).toHaveTextContent('Ưu tiên');
    expect(current).toHaveTextContent('Tác động từ ghi chú của Ngọc');
    expect(current).toHaveTextContent('Chưa áp dụng được ghi chú');

    const form = within(
      await screen.findByRole('form', { name: 'Câu hỏi của trợ lý' })
    );
    expect(form.getByLabelText('Số ngày')).toHaveValue(2);
    expect(form.getByLabelText('Số phương án')).toHaveValue(1);
    expect(form.queryByText(/Tôi vừa nói/)).not.toBeInTheDocument();
    expect(form.queryByText(/Yêu cầu của chuyến đi/)).not.toBeInTheDocument();
    expect(
      form.getByText('Mức tác động cần được xem lại trước khi giải.')
    ).toBeInTheDocument();
    expect(form.getByText(/đau gối, chịu nóng kém/)).toBeInTheDocument();
    expect(
      form.getByText('Rose vừa là địa điểm bắt buộc vừa bị loại.')
    ).toBeInTheDocument();
    expect(form.getByRole('radio', { name: 'Nhẹ' })).toBeChecked();
    expect(form.getByText('Ngày kết thúc')).toBeInTheDocument();
    expect(form.queryByLabelText('Ngày kết thúc')).not.toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(
      /fatigue_scale|value_factor|max_leg_minutes|member_requirement|source_label/
    );

    await user.clear(form.getByLabelText('Số ngày'));
    await user.type(form.getByLabelText('Số ngày'), '3');
    await user.click(form.getByRole('radio', { name: 'Nặng' }));
    await user.click(form.getByRole('button', { name: 'Xác nhận tham số' }));
    expect(mockedRun).toHaveBeenCalledWith(
      'trip-1',
      {
        accessToken: 'test-token',
        answer: {
          toolCallId: 'question-all',
          answers: {
            days: 3,
            plan_count: 1,
            'inferred.members.0.conditions.0.effects.0.level': 'nặng',
          },
        },
      },
      expect.any(Object)
    );
    await act(async () => done.resolve(undefined));
  });

  it('shows day, place, time and cost cards and keeps a suggestion', async () => {
    const user = userEvent.setup();
    render(<AssistantMockPage initialTripId='trip-1' />);
    await connect(user);

    await user.click(screen.getByRole('button', { name: 'Gợi ý phương án' }));

    expect(await screen.findByText('Phương án Hoàn Kiếm')).toBeInTheDocument();
    expect(screen.getByText('Ngày 1')).toBeInTheDocument();
    expect(screen.getByText('Đền Ngọc Sơn')).toBeInTheDocument();
    expect(screen.getByText(/08:15/)).toBeInTheDocument();
    expect(screen.getAllByText(/30\.000đ/).length).toBeGreaterThan(0);
    expect(screen.getByText(/850\.000đ/)).toBeInTheDocument();

    await user.type(screen.getByLabelText('Tên phương án'), 'Lịch cuối tuần');
    await user.click(screen.getByRole('button', { name: 'Giữ phương án' }));

    expect(mockedApi.keep).toHaveBeenCalledWith(
      'trip-1',
      'plan-1',
      'Lịch cuối tuần',
      'test-token'
    );
    expect(mockedApi.keptPlans).toHaveBeenCalledTimes(2);
  });
});
