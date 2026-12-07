import type { ToolCallResultEvent } from '@ag-ui/core';

import { HttpAgent } from '@ag-ui/client';

import { API_URL } from '@/shared/lib/api';

export type AssistantRunHandlers = {
  onPlan: (planId: string) => void;
  onStage: (stage: string) => void;
  onAnswer: (answer: string) => void;
  onError?: (message: string) => void;
  onRunStarted: (requestId: string) => void;
};

const stepStage = (name: string) => {
  if (name === 'thinking') return 'Đang suy nghĩ';
  if (name === 'solving') return 'Đang giải lịch trình';
  return `Đang xử lý: ${name}`;
};

const planIdFromToolResult = (event: ToolCallResultEvent) => {
  if (typeof event.content !== 'string') return undefined;
  try {
    const body = JSON.parse(event.content) as {
      plan_id?: string;
      data?: { plan_id?: string };
    };
    return body.plan_id ?? body.data?.plan_id;
  } catch {
    return undefined;
  }
};

/** Gin owns both SSE routes; only the transport URL differs for a retry. */
export function runAssistantRequest(
  tripId: string,
  options: {
    text?: string;
    retryOf?: string;
    accessToken: string;
    answer?: {
      toolCallId: string;
      answers: Record<string, number | string | boolean | string[]>;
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
    fetch: (url, init) => {
      if (options.answer && typeof init?.body === 'string') {
        const body = JSON.parse(init.body) as Record<string, unknown>;
        body.answer = {
          answers: options.answer.answers,
          tool_call_id: options.answer.toolCallId,
        };
        init = { ...init, body: JSON.stringify(body) };
      }
      return fetch(url, { ...init, credentials: 'include' });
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
        handlers.onStage(`Đang gọi công cụ: ${event.toolCallName}`);
      },
      onTextMessageContentEvent: ({ event, textMessageBuffer }) => {
        handlers.onStage('Đang viết câu trả lời');
        handlers.onAnswer(textMessageBuffer + event.delta);
      },
      onToolCallResultEvent: ({ event }) => {
        if (tools.get(event.toolCallId) !== 'suggest_itinerary') return;
        const planId = planIdFromToolResult(event);
        if (planId) handlers.onPlan(planId);
      },
    }
  );

  return { agent, finished };
}
