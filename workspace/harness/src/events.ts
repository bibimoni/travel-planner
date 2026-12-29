import { contentToText, EventType, PROTOCOL_VERSION, type AGUIEvent } from "@ag-ui/core";
import type { JsonAgentSessionEvent } from "@earendil-works/pi-coding-agent";
import { asksForm } from "./gin-tools.js";

type AssistantUpdate = Extract<JsonAgentSessionEvent, { type: "message_update" }>["assistantMessageEvent"];

export const RUN_FAILED_MESSAGE = "Đã có lỗi xảy ra, vui lòng thử lại.";

export class ToolCallLimitError extends Error {
  constructor(readonly limit: number) {
    super(`The assistant exceeded the limit of ${limit} tool calls.`);
    this.name = "ToolCallLimitError";
  }
}

/** One stateful translator per process/run: Pi content indexes are not AG-UI ids. */
export class EventTranslator {
  private started = false;
  private terminal = false;
  private failed = false;
  private assistant = 0;
  private turn = 0;
  private calls = 0;
  private waitingForAnswer = false;
  private readonly texts = new Set<string>();
  private readonly tools = new Map<number, { id: string; name: string; open: boolean }>();

  constructor(private readonly ids: { threadId: string; runId: string }, readonly maxToolCalls: number) {}

  translate(event: JsonAgentSessionEvent): AGUIEvent[] {
    if (this.terminal) return [];
    switch (event.type) {
      case "agent_start":
        return this.runStarted();
      case "turn_start":
        this.turn += 1;
        return [...this.runStarted(), { type: EventType.STEP_STARTED, stepName: `thinking:${this.turn}` }];
      case "message_start":
        if (event.message.role === "assistant") this.assistant += 1;
        return [];
      case "message_update":
        return this.messageUpdate(event.assistantMessageEvent);
      case "message_end":
        return this.messageEnd(event.message);
      case "tool_execution_start":
        this.calls += 1;
        if (this.calls > this.maxToolCalls) throw new ToolCallLimitError(this.maxToolCalls);
        return [];
      case "tool_execution_end": {
        const content = contentToText(event.result.content);
        const details = event.result.details as { status?: unknown } | undefined;
        const asks = event.toolName === "ask_user" ? details?.status === "pending"
          : (event.toolName === "suggest_itinerary" || event.toolName === "draft_trip") && asksForm(details);
        if (asks && !event.isError) {
          this.waitingForAnswer = true;
        }
        return [{
          type: EventType.TOOL_CALL_RESULT,
          messageId: `${this.ids.runId}:tool:${event.toolCallId}`,
          toolCallId: event.toolCallId,
          content,
          role: "tool",
        }];
      }
      case "turn_end":
        return [{ type: EventType.STEP_FINISHED, stepName: `thinking:${this.turn}` }];
      case "agent_settled":
        if (this.failed) {
          this.terminal = true;
          return [];
        }
        this.terminal = true;
        if (event.aborted && !this.waitingForAnswer) return this.error("The assistant run was cancelled.", "RUN_CANCELLED", true);
        return [...this.runStarted(), { type: EventType.RUN_FINISHED, threadId: this.ids.threadId, runId: this.ids.runId }];
      default:
        return [];
    }
  }

  failure(message: string): AGUIEvent[] {
    return this.error(message, "RUN_ERROR");
  }

  private messageUpdate(event: AssistantUpdate): AGUIEvent[] {
    switch (event.type) {
      case "text_start": {
        const id = this.messageID(event.contentIndex);
        if (this.texts.has(id)) return [];
        this.texts.add(id);
        return [...this.runStarted(), { type: EventType.TEXT_MESSAGE_START, messageId: id, role: "assistant" }];
      }
      case "text_delta":
        return [...this.runStarted(), { type: EventType.TEXT_MESSAGE_CONTENT, messageId: this.messageID(event.contentIndex), delta: event.delta }];
      case "text_end": {
        const id = this.messageID(event.contentIndex);
        this.texts.delete(id);
        return [{ type: EventType.TEXT_MESSAGE_END, messageId: id }];
      }
      case "toolcall_start":
        this.tools.set(event.contentIndex, { id: event.id, name: event.toolName, open: true });
        return [...this.runStarted(), {
          type: EventType.TOOL_CALL_START, toolCallId: event.id, toolCallName: event.toolName,
        }];
      case "toolcall_delta": {
        const call = this.tools.get(event.contentIndex);
        return call ? [{ type: EventType.TOOL_CALL_ARGS, toolCallId: call.id, delta: event.delta }] : [];
      }
      case "toolcall_end": {
        const call = this.tools.get(event.contentIndex);
        if (!call || !call.open) return [];
        call.open = false;
        return [{ type: EventType.TOOL_CALL_END, toolCallId: call.id }];
      }
      case "error": {
        const message: string = typeof event.error === "string" ? event.error : "The model stream failed.";
        if (this.waitingForAnswer) return [];
        return this.providerError(message);
      }
      default:
        return [];
    }
  }

  private messageEnd(message: { role: string; stopReason?: string; errorMessage?: string }): AGUIEvent[] {
    const output: AGUIEvent[] = [];
    // Providers normally send text_end/toolcall_end; close anything a broken stream left open.
    for (const id of this.texts) output.push({ type: EventType.TEXT_MESSAGE_END, messageId: id });
    this.texts.clear();
    for (const call of this.tools.values()) {
      if (call.open) {
        output.push({ type: EventType.TOOL_CALL_END, toolCallId: call.id });
      }
      call.open = false;
    }
    // After a form is asked the run is being stopped by us, whatever Pi calls the abort.
    if (message.role === "assistant" && (message.stopReason === "error" || message.errorMessage) && !this.waitingForAnswer) {
      output.push(...this.providerError(message.errorMessage || "The model failed."));
    }
    return output;
  }

  /** Provider errors carry account and request details: they go to the log, never to the member. */
  private providerError(message: string): AGUIEvent[] {
    if (!this.failed) console.error(`harness: run ${this.ids.runId} failed: ${message}`);
    return this.error(RUN_FAILED_MESSAGE);
  }

  private error(message: string, code = "RUN_ERROR", force = false): AGUIEvent[] {
    if (this.failed && !force) return [];
    this.failed = true;
    this.terminal = true;
    return [...this.runStarted(), { type: EventType.RUN_ERROR, message, code }];
  }

  private runStarted(): AGUIEvent[] {
    if (this.started) return [];
    this.started = true;
    return [{
      type: EventType.RUN_STARTED, threadId: this.ids.threadId, runId: this.ids.runId,
      protocolVersion: PROTOCOL_VERSION,
    }];
  }

  private messageID(index: number): string {
    return `${this.ids.runId}:message:${this.assistant}:${index}`;
  }
}
