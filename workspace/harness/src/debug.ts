import { contentToText, type ContentPart } from "@ag-ui/core";
import type { JsonAgentSessionEvent } from "@earendil-works/pi-coding-agent";

/** What a developer reads of one Pi event: the prompt, the thinking, the tool calls with their results, the answer. */
export function debugLines(event: JsonAgentSessionEvent): string[] {
  if (event.type === "tool_execution_end") {
    return [`[TOOL RESULT] ${event.toolName}${event.isError ? " (error)" : ""}\n${contentToText(event.result.content)}`];
  }
  if (event.type !== "message_end") return [];
  const { message } = event;
  if (message.role === "user") return [`[PROMPT]\n${contentToText(message.content as string | ContentPart[])}`];
  if (message.role !== "assistant") return [];
  const lines = message.content.map((part) => {
    switch (part.type) {
      case "thinking": return `[THINKING]\n${part.thinking}`;
      case "toolCall": return `[TOOL CALL] ${part.name}\n${JSON.stringify(part.arguments, null, 2)}`;
      default: return `[ANSWER]\n${part.text}`;
    }
  });
  if (message.errorMessage) lines.push(`[ERROR] ${message.errorMessage}`);
  return lines;
}
