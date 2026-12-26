import { contentToText, EventType, type ContentPart, type Message } from "@ag-ui/core";
import { RpcClient } from "@earendil-works/pi-coding-agent";
import { readFile } from "node:fs/promises";
import { summarizeWithPi, type CompactionRequest, type SummaryResult } from "./compaction.js";
import type { HarnessConfig } from "./config.js";
import { debugLines } from "./debug.js";
import { EventTranslator, RUN_FAILED_MESSAGE } from "./events.js";
import { GinTransport, HTTPStatusError, type ClaimedRun, type HarnessRunInput } from "./gin.js";
import { historyPrompt } from "./history.js";
import { RunReporter } from "./reporter.js";
import { RunTokenBudget } from "./tokens.js";

type Summarize = (request: CompactionRequest, signal?: AbortSignal) => Promise<SummaryResult>;

type StopOutcome = { kind: "gone" | "stopped" } | { kind: "failure"; message: string };

// Takes the service token out of the environment. Every Pi child inherits this process's
// environment, and the token claims any run, so it stays in the Harness alone.
export function takeServiceToken(env: NodeJS.ProcessEnv = process.env): string {
  const token = env.HARNESS_SERVICE_TOKEN ?? "";
  delete env.HARNESS_SERVICE_TOKEN;
  return token;
}

export class HarnessRunner {
  private readonly gin: GinTransport;
  private running = false;
  private active = 0;
  private readonly tasks = new Set<Promise<void>>();
  private readonly stoppers = new Map<string, () => void>();
  private pollTask: Promise<void> | null = null;
  private claimAbort: AbortController | null = null;
  private wake: (() => void) | null = null;

  constructor(
    private readonly config: HarnessConfig,
    private readonly serviceToken: string,
    private readonly summarize: Summarize = (request, signal) => summarizeWithPi(config, request, signal),
  ) {
    if (!serviceToken) throw new Error("HARNESS_SERVICE_TOKEN is required");
    this.gin = new GinTransport(config.apiUrl, config.httpTimeoutMs);
  }

  async start() {
    if (this.running) return;
    this.running = true;
    this.pollTask = this.poll();
  }

  async stop() {
    if (!this.running) return;
    this.running = false;
    this.claimAbort?.abort();
    this.wake?.();
    for (const stop of this.stoppers.values()) stop();
    if (this.pollTask) await this.pollTask;
    await Promise.allSettled([...this.tasks]);
  }

  private async poll() {
    while (this.running) {
      if (this.active >= this.config.maxConcurrentRuns) {
        await new Promise<void>((resolve) => { this.wake = resolve; });
        continue;
      }
      try {
        this.claimAbort = new AbortController();
        const run = await this.gin.claim(this.serviceToken, this.claimAbort.signal);
        if (run) {
          this.active += 1;
          const task = this.execute(run).catch((error) => {
            console.error(`harness: run ${run.input.runId} failed: ${messageOf(error)}`);
          }).finally(() => {
            this.active -= 1;
            this.tasks.delete(task);
            this.wake?.();
            this.wake = null;
          });
          this.tasks.add(task);
        } else {
          await sleep(this.config.retryIntervalMs);
        }
      } catch (error) {
        if (this.running) console.error(`harness: claim failed: ${messageOf(error)}`);
        if (this.running) await sleep(this.config.retryIntervalMs);
      }
    }
  }

  private async execute(run: ClaimedRun) {
    const runID = run.input.runId;
    const threadId = run.input.threadId;
    const abort = new AbortController();
    const budget = new RunTokenBudget(this.config.maxRunTokens);
    const translator = new EventTranslator({ threadId, runId: runID }, this.config.maxToolCalls);
    let resolveStop!: (outcome: StopOutcome) => void;
    const stopped = new Promise<StopOutcome>((resolve) => { resolveStop = resolve; });
    let requestStop = (outcome: StopOutcome) => {
      void outcome;
    };
    requestStop = (() => {
      let once = false;
      return (outcome: StopOutcome) => {
        if (once) return;
        once = true;
        abort.abort();
        resolveStop(outcome);
      };
    })();
    this.stoppers.set(runID, () => requestStop({ kind: "stopped" }));

    const reporter = new RunReporter(this.gin, runID, run.token, this.config.flushIntervalMs, () => {
      requestStop({ kind: "gone" });
    });
    const remaining = Math.max(0, Math.min(this.config.runTimeoutMs, run.deadline.getTime() - Date.now()));
    const deadline = setTimeout(() => requestStop({ kind: "failure", message: "The assistant ran out of time." }), remaining);
    let checking = false;
    const cancelPoll = setInterval(async () => {
      if (checking) return;
      checking = true;
      try {
        if (await this.gin.runStatus(runID, run.token) !== "processing") requestStop({ kind: "gone" });
      } catch (error) {
        if (error instanceof HTTPStatusError && error.status === 410) requestStop({ kind: "gone" });
        else console.error(`harness: status poll failed for ${runID}: ${messageOf(error)}`);
      } finally {
        checking = false;
      }
    }, this.config.cancelPollIntervalMs);

    const client = new RpcClient({
      cliPath: this.config.piCliPath,
      cwd: this.config.cwd,
      provider: this.config.provider,
      model: this.config.model,
      args: [
        "--no-session", "--agent-dir", this.config.agentDir,
        "--no-extensions", "-e", this.config.extensionPath, "--no-mcp",
        "--no-skills", ...this.config.skillPaths.flatMap((path) => ["--skill", path]),
        "--no-context-files", "--system-prompt", this.config.systemPromptPath,
        "--no-builtin-tools",
      ],
      env: {
        AGENT_RUN_TOKEN: run.token,
        HARNESS_API_URL: this.config.apiUrl,
        HARNESS_TOOL_TIMEOUT_MS: String(this.config.httpTimeoutMs),
        HARNESS_MAX_TOOL_CALLS: String(this.config.maxToolCalls),
        HARNESS_ASK_USER_MAX_QUESTIONS: String(this.config.askUserMaxQuestions),
      },
    });
    let outcome: StopOutcome | null = null;
    let unsubscribe = () => {};
    try {
      let summary = run.input.context_summary ?? "";
      let promptMessages = run.input.messages;
      if (compactionRequested(run.input)) {
        const result = await this.summarize({
          fold: run.input.fold!, recent: run.input.recent!,
          previousSummary: run.input.previous_summary!, summaryMaxTokens: run.input.summary_max_tokens!,
        }, abort.signal);
        budget.add(result.usage);
        if (result.stopReason !== "length") {
          if (result.stopReason !== "stop") {
            console.error(`harness: context summary failed for ${runID}: ${result.errorMessage}`);
            throw new Error(RUN_FAILED_MESSAGE);
          }
          if (!result.text.trim()) throw new Error("The context summary was empty.");
          summary = result.text;
          reporter.push([{
            type: EventType.CUSTOM, name: "context_summary", value: {
              summary, last_folded_request_id: run.input.last_folded_request_id,
              base_revision: run.input.context_summary_revision,
            },
          }]);
        }
        // This also covers a discarded length-cut response: old summary + hard-trimmed recent.
        promptMessages = fitPromptMessages(
          await readFile(this.config.systemPromptPath, "utf8"), run.input,
          promptMessages, summary,
        );
      }
      let eventFailure = false;
      let settle!: () => void;
      const settled = new Promise<void>((resolve) => { settle = resolve; });
      unsubscribe = client.onEvent((event) => {
        if (this.config.debug) for (const line of debugLines(event)) console.log(`\n${line}`);
        if (event.type === "agent_settled") settle();
        if (eventFailure) return;
        try {
          budget.observe(event);
          reporter.push(translator.translate(event));
        } catch (error) {
          eventFailure = true;
          requestStop({ kind: "failure", message: messageOf(error) });
        }
      });
      await client.start();
      if (!this.running) requestStop({ kind: "stopped" });
      else {
        const disposition = await client.prompt(historyPrompt(promptMessages, {
          tripContext: run.input.trip_context, summary,
        }));
        if (disposition === "handled") requestStop({ kind: "failure", message: "The prompt did not start an assistant run." });
      }
      outcome = await Promise.race([stopped, settled.then(() => null)]);
    } catch (error) {
      outcome = { kind: "failure", message: messageOf(error) };
    } finally {
      clearTimeout(deadline);
      clearInterval(cancelPoll);
      unsubscribe();
      if (outcome?.kind === "failure") reporter.push(translator.failure(outcome.message));
      await client.stop();
      await reporter.close();
      this.stoppers.delete(runID);
    }
  }
}

function compactionRequested(input: HarnessRunInput): boolean {
  const any = input.fold !== undefined || input.recent !== undefined || input.previous_summary !== undefined;
  if (!any) return false;
  if (!Array.isArray(input.fold) || !Array.isArray(input.recent) || typeof input.previous_summary !== "string" ||
      !Number.isSafeInteger(input.summary_max_tokens) || input.summary_max_tokens! <= 0 ||
      !Number.isSafeInteger(input.max_input_tokens) || input.max_input_tokens! <= 0) {
    throw new Error("Gin's compaction input is incomplete");
  }
  if (input.fold.length > 0 &&
      (typeof input.last_folded_request_id !== "string" || input.last_folded_request_id === "" ||
       !Number.isSafeInteger(input.context_summary_revision) || input.context_summary_revision! < 0)) {
    throw new Error("Gin's compaction checkpoint is missing");
  }
  return input.fold.length > 0;
}

function fitPromptMessages(
  systemPrompt: string,
  input: HarnessRunInput,
  messages: Message[],
  summary: string,
): Message[] {
  const recent = input.recent!;
  const newTurn = messages.slice(recent.length);
  const groups: Array<{ id: string; messages: Message[] }> = [];
  for (const message of recent) {
    const id = message.id.split(":", 1)[0] || message.id;
    if (groups.at(-1)?.id === id) groups.at(-1)!.messages.push(message);
    else groups.push({ id, messages: [message] });
  }
  const total = () => estimateText(systemPrompt) + estimateText(input.trip_context ?? "") +
    estimateText(summary) + estimateMessages(groups.flatMap((group) => group.messages)) + estimateMessages(newTurn);
  while (groups.length > 0 && total() > input.max_input_tokens!) groups.shift();
  if (total() > input.max_input_tokens!) throw new Error("The fixed context and new turn exceed max_input_tokens.");
  return [...groups.flatMap((group) => group.messages), ...newTurn];
}

function estimateMessages(messages: Message[]): number {
  return messages.reduce((sum, message) => {
    let chars = contentToText(message.content as string | ContentPart[] | undefined).length;
    if (message.role === "assistant") {
      for (const call of message.toolCalls ?? []) chars += call.function.name.length + call.function.arguments.length;
    }
    return sum + Math.ceil(chars / 4);
  }, 0);
}
function estimateText(text: string): number { return Math.ceil(text.length / 4); }

function sleep(ms: number) {
  return new Promise<void>((resolve) => setTimeout(resolve, ms));
}
function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}
