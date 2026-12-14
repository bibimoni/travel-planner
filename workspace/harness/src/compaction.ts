import { contentToText, type ContentPart, type Message } from "@ag-ui/core";
import { ModelRuntime } from "@earendil-works/pi-coding-agent";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import type { HarnessConfig } from "./config.js";

export interface TokenUsage { input: number; output: number }
export interface CompactionRequest {
  fold: Message[];
  recent: Message[];
  previousSummary: string;
  summaryMaxTokens: number;
}
export interface SummaryResult {
  text: string;
  stopReason: string;
  usage: TokenUsage;
  errorMessage?: string;
}

type CompletionResponse = {
  content: Array<{ type: string; text?: string }>;
  stopReason: string;
  usage?: TokenUsage;
  errorMessage?: string;
};
type Completion = (context: unknown, options: unknown) => Promise<CompletionResponse>;

/** One standalone model completion; no agent session and no tools are involved. */
export async function summarizeWithPi(
  config: HarnessConfig,
  request: CompactionRequest,
  signal?: AbortSignal,
  injected?: Completion,
): Promise<SummaryResult> {
  const systemPrompt = await readFile(config.compactPromptPath, "utf8");
  const prompt = [
    `<conversation>\n${serializeCompactionTranscript(request.fold)}\n</conversation>`,
    `<previous-summary>\n${request.previousSummary}\n</previous-summary>`,
  ].join("\n\n");
  const complete = injected ?? (async (context: unknown, options: unknown) => {
    const runtime = await ModelRuntime.create({
      modelsPath: join(config.agentDir, "models.json"),
      authPath: join(config.agentDir, "auth.json"),
      refreshOnCreate: false,
    });
    const model = runtime.getModel(config.provider, config.model);
    if (!model) throw new Error(`Model ${config.provider}/${config.model} is not configured`);
    return runtime.completeSimple(model, context as any, options as any) as unknown as CompletionResponse;
  });
  const response = await complete({
    systemPrompt,
    messages: [{ role: "user", content: [{ type: "text", text: prompt }], timestamp: Date.now() }],
  }, { maxTokens: request.summaryMaxTokens, toolChoice: "none", signal });
  return {
    text: response.content.filter((block) => block.type === "text").map((block) => block.text ?? "").join(""),
    stopReason: response.stopReason,
    usage: { input: response.usage?.input ?? 0, output: response.usage?.output ?? 0 },
    ...(response.errorMessage === undefined ? {} : { errorMessage: response.errorMessage }),
  };
}

/** Matches Pi's labelled transcript so the model summarizes rather than continues it. */
export function serializeCompactionTranscript(messages: Message[]): string {
  const parts: string[] = [];
  for (const message of messages) {
    const content = contentToText(message.content as string | ContentPart[] | undefined);
    if (message.role === "user") {
      if (content) parts.push(`[User]: ${content}`);
    } else if (message.role === "assistant") {
      if (content) parts.push(`[Assistant]: ${content}`);
      const calls = (message.toolCalls ?? []).map((call) => {
        const raw = call.function.arguments;
        let args: Record<string, unknown> = {};
        if (typeof raw === "string") {
          try { args = JSON.parse(raw) as Record<string, unknown>; } catch { /* keep the invalid call out of conclusions */ }
        }
        const formatted = Object.entries(args).map(([key, value]) => `${key}=${JSON.stringify(value)}`).join(", ");
        return `${call.function.name}(${formatted})`;
      });
      if (calls.length > 0) parts.push(`[Assistant tool calls]: ${calls.join("; ")}`);
    } else if (message.role === "tool" && content) {
      parts.push(`[Tool result]: ${truncateToolResult(content)}`);
    }
  }
  return parts.join("\n\n");
}

function truncateToolResult(text: string): string {
  const maxChars = 2000;
  if (text.length <= maxChars) return text;
  return `${text.slice(0, maxChars)}\n\n[... ${text.length - maxChars} more characters truncated]`;
}
