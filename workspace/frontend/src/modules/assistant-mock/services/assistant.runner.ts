import type { AskUserValue } from '../types';

import { HttpAgent } from '@ag-ui/client';

import { API_URL, ApiError } from '@/shared/lib/api';

export type AssistantRunHandlers = {
  onPlan: (planId: string) => void;
  onStage: (stage: string) => void;
  onAnswer: (answer: string) => void;
  onError?: (message: string) => void;
  onRunStarted: (requestId: string) => void;
};

// Step and tool names are internal (`thinking:1`, `ask_user`): members see these instead.
const stepStage = (name: string) => {
  if (name.startsWith('thinking')) return 'Đang suy nghĩ';
  if (name.startsWith('solving')) return 'Đang giải lịch trình';
  return 'Đang xử lý';
};

const TOOL_STAGES: Record<string, string> = {
  faq: 'Đang tra cứu thông tin',
  suggest_itinerary: 'Đang lập lịch trình',
  ask_user: 'Đang chuẩn bị câu hỏi cho bạn',
};

type ToolPlans = { plan_id?: string; plans?: { plan_id: string }[] };

export const planIdsFromToolResult = (content: unknown) => {
  if (typeof content !== 'string') return [];
  try {
    const body = JSON.parse(content) as ToolPlans & { data?: ToolPlans };
    const result = body.data ?? body;
    return [
      ...new Set(
        [
          result.plan_id,
          ...(result.plans ?? []).map(plan => plan.plan_id),
        ].filter((id): id is string => Boolean(id))
      ),
    ];
  } catch {
    return [];
  }
};

/** Gin owns both SSE routes; only the transport URL differs for a retry. */
export function runAssistantRequest(
  tripId: string,
  options: {
    text?: string;
    retryOf?: string;
    /** Asked in the group chat: the server posts the answer there. */
    public?: boolean;
    accessToken: string;
    answer?: {
      toolCallId: string;
      answers: Record<string, AskUserValue>;
    };
  },
  handlers: AssistantRunHandlers
) {
  const path = options.retryOf
    ? `/trips/${tripId}/system-requests/${options.retryOf}/retry`
    : `/trips/${tripId}/system-requests`;
  const agent = new HttpAgent({
    threadId: tripId,
    url: `${API_URL}${path}`,
    headers: { Authorization: `Bearer ${options.accessToken}` },
    initialMessages: options.text
      ? [
          {
            role: 'user',
            content: options.text,
            id: crypto.randomUUID(),
          },
        ]
      : [],
    fetch: async (url, init) => {
      if (options.public && typeof init?.body === 'string') {
        const body = JSON.parse(init.body) as Record<string, unknown>;
        init = {
          ...init,
          body: JSON.stringify({ ...body, visibility: 'public' }),
        };
      }
      if (options.answer && typeof init?.body === 'string') {
        const body = JSON.parse(init.body) as Record<string, unknown>;
        body.answer = {
          answers: options.answer.answers,
          tool_call_id: options.answer.toolCallId,
        };
        init = { ...init, body: JSON.stringify(body) };
      }
      const response = await fetch(url, { ...init, credentials: 'include' });
      if (!response.ok) {
        const error = await response.json().catch(() => null);
        throw new ApiError(
          response.status,
          error?.message || 'Chưa gửi được yêu cầu đến trợ lý.',
          error?.code
        );
      }
      return response;
    },
  });
  const tools = new Map<string, string>();

  const finished = agent.runAgent(
    {},
    {
      onStepStartedEvent: ({ event }) => {
        handlers.onStage(stepStage(event.stepName));
      },
      onRunErrorEvent: ({ event }) => {
        handlers.onStage('Lỗi');
        handlers.onError?.(event.message);
      },
      onRunFinishedEvent: ({ event }) => {
        handlers.onStage(event.result === 'cancelled' ? 'Đã hủy' : 'Hoàn tất');
      },
      onRunStartedEvent: ({ event }) => {
        handlers.onRunStarted(event.runId);
        handlers.onStage('Đang xử lý');
      },
      onToolCallStartEvent: ({ event }) => {
        tools.set(event.toolCallId, event.toolCallName);
        handlers.onStage(TOOL_STAGES[event.toolCallName] ?? 'Đang xử lý');
      },
      onTextMessageContentEvent: ({ event, textMessageBuffer }) => {
        handlers.onStage('Đang viết câu trả lời');
        handlers.onAnswer(textMessageBuffer + event.delta);
      },
      onToolCallResultEvent: ({ event }) => {
        if (tools.get(event.toolCallId) !== 'suggest_itinerary') return;
        for (const planId of planIdsFromToolResult(event.content)) {
          handlers.onPlan(planId);
        }
      },
    }
  );

  return { agent, finished };
}
