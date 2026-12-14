import type { JsonAgentSessionEvent } from "@earendil-works/pi-coding-agent";
import type { TokenUsage } from "./compaction.js";

export const RUN_TOKEN_LIMIT_MESSAGE = "Trợ lý đã dùng hết giới hạn cho yêu cầu này.";

/** Streaming usage is cumulative per assistant message; commit it once at message_end. */
export class RunTokenBudget {
  private committed = 0;
  private current = 0;

  constructor(private readonly limit: number) {}

  add(usage: TokenUsage) {
    this.committed += tokens(usage);
    this.check();
  }

  observe(event: JsonAgentSessionEvent) {
    if (event.type === "message_start" && event.message.role === "assistant") {
      this.current = 0;
    } else if (event.type === "message_update") {
      this.current = tokens(event.usage);
      this.check();
    } else if (event.type === "message_end" && event.message.role === "assistant") {
      const final = tokens(event.message.usage);
      this.committed += final > 0 ? final : this.current;
      this.current = 0;
      this.check();
    }
  }

  private check() {
    if (this.committed + this.current > this.limit) throw new Error(RUN_TOKEN_LIMIT_MESSAGE);
  }
}

function tokens(usage: TokenUsage | undefined): number {
  return (usage?.input ?? 0) + (usage?.output ?? 0);
}
