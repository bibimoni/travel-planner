import type { Plan, SystemRequest } from '../types';

import { it, vi, expect, beforeEach } from 'vitest';

import { ApiError } from '@/shared/lib/api';

import { assistantApi, listAssistantRequests } from './assistant.api';
import {
  restoreSuggestions,
  rememberSolverSuggestions,
} from './suggestions.restore';

vi.mock('./assistant.api', () => ({
  listAssistantRequests: vi.fn(),
  assistantApi: { getPlan: vi.fn() },
}));

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const userId = 'u-an';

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

const aiRequest = (createdAt: string, id: string): SystemRequest => ({
  createdAt,
  id: `rq-${id}`,
  status: 'completed',
  answer: 'Đây là gợi ý',
  body: 'gợi ý phương án',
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

beforeEach(() => {
  localStorage.clear();
  vi.mocked(assistantApi.getPlan).mockReset();
  vi.mocked(listAssistantRequests).mockReset();
  vi.mocked(listAssistantRequests).mockResolvedValue([]);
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

it('quietly drops a plan kept, deleted or refused since the answer', async () => {
  rememberSolverSuggestions(userId, tripId, [
    'kept',
    'gone',
    'refused',
    'still',
  ]);
  served({
    still: plan('still'),
    kept: plan('kept', 'kept'),
    refused: new ApiError(403, 'Bạn không có quyền làm việc này.', 'FORBIDDEN'),
  });

  expect(await restoreSuggestions(tripId, userId)).toEqual({
    answer: '',
    plans: [plan('still')],
  });

  served({ kept: plan('kept', 'kept') });
  rememberSolverSuggestions(userId, tripId, ['kept']);
  expect(await restoreSuggestions(tripId, userId)).toBeNull();
});

it('fails instead of forgetting a suggestion when the server cannot answer', async () => {
  rememberSolverSuggestions(userId, tripId, ['still']);
  served({
    still: new ApiError(
      503,
      'Dịch vụ tạm thời gián đoạn. Bạn thử lại sau nhé.',
      'UNAVAILABLE'
    ),
  });

  await expect(restoreSuggestions(tripId, userId)).rejects.toThrow(
    'Dịch vụ tạm thời gián đoạn'
  );
});

it('lets the newest of the AI answer and the solver answer win', async () => {
  served({ 'ai-1': plan('ai-1'), 'solver-1': plan('solver-1') });
  rememberSolverSuggestions(userId, tripId, ['solver-1']);

  vi.mocked(listAssistantRequests).mockResolvedValue([
    aiRequest(new Date(Date.now() - 60_000).toISOString(), 'ai-1'),
  ]);
  expect(
    (await restoreSuggestions(tripId, userId))?.plans.map(item => item.id)
  ).toEqual(['solver-1']);

  vi.mocked(listAssistantRequests).mockResolvedValue([
    aiRequest(new Date(Date.now() + 60_000).toISOString(), 'ai-1'),
  ]);
  expect(await restoreSuggestions(tripId, userId)).toEqual({
    plans: [plan('ai-1')],
    answer: 'Đây là gợi ý',
  });
});
