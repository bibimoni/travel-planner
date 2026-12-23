import type { Plan, SystemRequest } from '../types';

import { it, vi, expect, afterEach, beforeEach } from 'vitest';

import { ApiError } from '@/shared/lib/api';

import { assistantApi, listAssistantRequests } from './assistant.api';
import {
  hideSuggestions,
  restoreSuggestions,
  rememberSolverSuggestions,
} from './suggestions.restore';

vi.mock('./assistant.api', () => ({
  listAssistantRequests: vi.fn(),
  assistantApi: { getPlan: vi.fn() },
}));

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const userId = 'u-an';
let now: number;

const plan = (id: string, status: Plan['status'] = 'suggested'): Plan => ({
  id,
  tripId,
  status,
  days: [],
  totalCostVnd: 0,
  endDate: '2030-05-11',
  startDate: '2030-05-10',
  title: `Phương án ${id}`,
});

const aiRequest = (createdAt: number, id: string): SystemRequest => ({
  id: `rq-${id}`,
  status: 'completed',
  answer: 'Đây là gợi ý',
  body: 'gợi ý phương án',
  createdAt: new Date(createdAt).toISOString(),
  toolCalls: [
    {
      args: {},
      status: 'done',
      toolCallId: `call-${id}`,
      toolName: 'suggest_itinerary',
      result: JSON.stringify({ plans: [{ plan_id: id }] }),
    },
  ],
});

const served = (plans: Record<string, Plan | Error>) => {
  vi.mocked(assistantApi.getPlan).mockImplementation(async (_tripId, id) => {
    const value = plans[id];
    if (!value)
      throw new ApiError(404, 'Phương án không còn.', 'PLAN_NOT_FOUND');
    if (value instanceof Error) throw value;
    return value;
  });
};

const ai = (createdAt: number, id: string) =>
  vi
    .mocked(listAssistantRequests)
    .mockResolvedValue([aiRequest(createdAt, id)]);

beforeEach(() => {
  now = Date.parse('2026-12-23T03:00:00Z');
  vi.spyOn(Date, 'now').mockImplementation(() => now);
  localStorage.clear();
  vi.mocked(assistantApi.getPlan).mockReset();
  vi.mocked(listAssistantRequests).mockReset();
  vi.mocked(listAssistantRequests).mockResolvedValue([]);
});

afterEach(() => {
  vi.restoreAllMocks();
});

it('remembers the ids of the last solver answer and reads the plans back', async () => {
  rememberSolverSuggestions(userId, tripId, ['p-1', 'p-2']);
  served({ 'p-1': plan('p-1'), 'p-2': plan('p-2') });

  expect(await restoreSuggestions(tripId, userId)).toEqual({
    answer: '',
    plans: [plan('p-1'), plan('p-2')],
  });
  expect(assistantApi.getPlan).toHaveBeenCalledWith(tripId, 'p-1');
});

it('quietly drops a plan kept, deleted, forbidden or in conflict since the answer', async () => {
  rememberSolverSuggestions(userId, tripId, [
    'kept',
    'gone',
    'forbidden',
    'conflict',
    'still',
  ]);
  served({
    still: plan('still'),
    kept: plan('kept', 'kept'),
    forbidden: new ApiError(
      403,
      'Bạn không có quyền làm việc này.',
      'FORBIDDEN'
    ),
    conflict: new ApiError(
      409,
      'Dữ liệu vừa thay đổi. Hãy tải lại rồi thử tiếp.',
      'CONFLICT'
    ),
  });

  expect(await restoreSuggestions(tripId, userId)).toEqual({
    answer: '',
    plans: [plan('still')],
  });

  served({ kept: plan('kept', 'kept') });
  rememberSolverSuggestions(userId, tripId, ['kept']);
  expect(await restoreSuggestions(tripId, userId)).toBeNull();
});

it('does not fall back to an older AI answer when the newest AI answer has no plans left', async () => {
  vi.mocked(listAssistantRequests).mockResolvedValue([
    aiRequest(now, 'ai-2'),
    aiRequest(now - 3_600_000, 'ai-1'),
  ]);
  served({ 'ai-1': plan('ai-1'), 'ai-2': plan('ai-2', 'kept') });

  expect(await restoreSuggestions(tripId, userId)).toBeNull();
});

it.each([
  [401, 'Bạn cần đăng nhập để tiếp tục.', 'UNAUTHENTICATED'],
  [429, 'Bạn thử lại sau vài phút', 'RATE_LIMITED'],
  [500, 'Đã có lỗi xảy ra. Bạn thử lại sau nhé.', 'INTERNAL_ERROR'],
  [503, 'Dịch vụ tạm thời gián đoạn. Bạn thử lại sau nhé.', 'UNAVAILABLE'],
])(
  'fails instead of forgetting a suggestion on %i',
  async (status, message, code) => {
    rememberSolverSuggestions(userId, tripId, ['still']);
    served({ still: new ApiError(status, message, code) });

    await expect(restoreSuggestions(tripId, userId)).rejects.toThrow(message);
  }
);

it('does not bring an older AI answer back when a newer solver answer has no plans left', async () => {
  ai(now - 600_000, 'ai-1');
  rememberSolverSuggestions(userId, tripId, ['solver-1']);
  served({ 'ai-1': plan('ai-1'), 'solver-1': plan('solver-1', 'kept') });

  expect(await restoreSuggestions(tripId, userId)).toBeNull();
});

it('lets the newest of the AI answer and the solver answer win', async () => {
  served({ 'ai-1': plan('ai-1'), 'solver-1': plan('solver-1') });
  rememberSolverSuggestions(userId, tripId, ['solver-1']);

  ai(now - 60_000, 'ai-1');
  expect(
    (await restoreSuggestions(tripId, userId))?.plans.map(item => item.id)
  ).toEqual(['solver-1']);

  ai(now + 60_000, 'ai-1');
  expect(await restoreSuggestions(tripId, userId)).toEqual({
    plans: [plan('ai-1')],
    answer: 'Đây là gợi ý',
  });
});

it('keeps hidden solver suggestions hidden until a newer answer arrives', async () => {
  rememberSolverSuggestions(userId, tripId, ['solver-1', 'solver-2']);
  served({ 'solver-1': plan('solver-1'), 'solver-2': plan('solver-2') });

  hideSuggestions(userId, tripId, ['solver-1', 'solver-2']);
  expect(await restoreSuggestions(tripId, userId)).toBeNull();
  // One hidden plan kept meanwhile does not bring the other one back.
  served({ 'solver-2': plan('solver-2') });
  expect(await restoreSuggestions(tripId, userId)).toBeNull();

  served({ 'solver-3': plan('solver-3') });
  rememberSolverSuggestions(userId, tripId, ['solver-3']);
  expect(await restoreSuggestions(tripId, userId)).toEqual({
    answer: '',
    plans: [plan('solver-3')],
  });
});

it('keeps hidden AI suggestions hidden until a newer AI answer arrives', async () => {
  served({ 'ai-1': plan('ai-1'), 'ai-2': plan('ai-2') });

  ai(now - 60_000, 'ai-1');
  hideSuggestions(userId, tripId, ['ai-1']);
  expect(await restoreSuggestions(tripId, userId)).toBeNull();

  ai(now + 60_000, 'ai-2');
  expect(await restoreSuggestions(tripId, userId)).toEqual({
    plans: [plan('ai-2')],
    answer: 'Đây là gợi ý',
  });
});
