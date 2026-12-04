import type { Plan, SystemRequest } from '../types';
import type { AssistantRunHandlers } from '../services/assistant.runner';

import userEvent from '@testing-library/user-event';
import { it, vi, expect, describe, beforeEach } from 'vitest';
import { act, render, screen, waitFor } from '@testing-library/react';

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
  },
}));

vi.mock('../services/assistant.runner', () => ({
  runAssistantRequest: vi.fn(),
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
