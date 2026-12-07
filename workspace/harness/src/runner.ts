import { RpcClient } from "@earendil-works/pi-coding-agent";
import type { HarnessConfig } from "./config.js";
import { EventTranslator } from "./events.js";
import { GinTransport, HTTPStatusError, type ClaimedRun } from "./gin.js";
import { historyPrompt } from "./history.js";
import { RunReporter } from "./reporter.js";

type StopOutcome = { kind: "gone" | "stopped" } | { kind: "failure"; message: string };

export class HarnessRunner {
  private readonly gin: GinTransport;
  private running = false;
  private active = 0;
  private readonly tasks = new Set<Promise<void>>();
  private readonly stoppers = new Map<string, () => void>();
  private pollTask: Promise<void> | null = null;
  private claimAbort: AbortController | null = null;
  private wake: (() => void) | null = null;

  constructor(private readonly config: HarnessConfig, private readonly serviceToken: string) {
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
      let settle!: () => void;
      const settled = new Promise<void>((resolve) => { settle = resolve; });
      unsubscribe = client.onEvent((event) => {
        try {
          reporter.push(translator.translate(event));
          if (event.type === "agent_settled") settle();
        } catch (error) {
          requestStop({ kind: "failure", message: messageOf(error) });
        }
      });
      await client.start();
      if (!this.running) requestStop({ kind: "stopped" });
      else {
        const disposition = await client.prompt(historyPrompt(run.input.messages));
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

function sleep(ms: number) {
  return new Promise<void>((resolve) => setTimeout(resolve, ms));
}
function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}
