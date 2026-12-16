import { EventType, type AGUIEvent } from "@ag-ui/core";
import { GinTransport, HTTPStatusError } from "./gin.js";

/** Serial batches keep event order; 410 is a cancellation signal, not a retryable error. */
export class RunReporter {
  private pending: AGUIEvent[] = [];
  private flushing: Promise<void> | null = null;
  private gone = false;
  private readonly timer: NodeJS.Timeout;

  constructor(
    private readonly gin: GinTransport,
    private readonly runID: string,
    private readonly token: string,
    flushIntervalMs: number,
    private readonly onGone: () => void,
  ) {
    this.timer = setInterval(() => this.flush().catch((error) => this.reportFailure(error)), flushIntervalMs);
    this.timer.unref();
  }

  push(events: AGUIEvent[]) {
    if (this.gone || events.length === 0) return;
    this.pending.push(...events);
    if (events.some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR)) {
      this.flush().catch((error) => this.reportFailure(error));
    }
  }

  async close() {
    clearInterval(this.timer);
    if (!this.gone) await this.flush();
  }

  flush(): Promise<void> {
    if (this.flushing) return this.flushing;
    this.flushing = this.send().finally(() => { this.flushing = null; });
    return this.flushing;
  }

  private async send() {
    while (!this.gone && this.pending.length > 0) {
      const batch = this.pending;
      this.pending = [];
      try {
        await this.gin.postEvents(this.runID, this.token, batch);
      } catch (error) {
        if (error instanceof HTTPStatusError && error.status === 410) {
          this.gone = true;
          this.pending = [];
          this.onGone();
          return;
        }
        this.pending = [...batch, ...this.pending];
        throw error;
      }
    }
  }

  private reportFailure(error: unknown) {
    console.error(`harness: could not post events for ${this.runID}: ${messageOf(error)}`);
  }
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}
