import assert from "node:assert/strict";
import { mkdtemp, readFile, writeFile } from "node:fs/promises";
import { createServer, type Server } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import type { HarnessConfig } from "../src/config.js";

export type TestJob = {
  id: string;
  token: string;
  messages?: unknown[];
  context?: Record<string, unknown>;
  deadline?: string;
};

export type PostedBatch = { runID: string; token: string; events: any[] };

export async function fakeGin(jobs: TestJob[], options: {
  events410?: boolean;
  status410?: boolean;
  suggestOutcome?: (body: string) => { status: number; body: unknown };
} = {}) {
  const queued = [...jobs];
  const claims: string[] = [];
  const batches: PostedBatch[] = [];
  const statuses: string[] = [];
  const tools: Array<{ name: string; token: string; query: string; body: string }> = [];
  const pending = [...jobs];
  const server = createServer(async (request, response) => {
    const url = new URL(request.url ?? "/", "http://fake");
    const token = (request.headers.authorization ?? "").replace(/^Bearer /, "");
    const body = await readBody(request);
    response.setHeader("content-type", "application/json");
    if (url.pathname === "/internal/harness/runs/claim") {
      claims.push(token);
      if (token !== "service-token") return reply(response, 401, { success: false });
      const job = queued.shift();
      if (!job) return response.writeHead(204).end();
      const data = {
        run_input: {
          threadId: `thread-${job.id}`,
          runId: job.id,
          messages: job.messages ?? [{ id: `latest-${job.id}`, role: "user", content: `question-${job.id}` }],
          tools: ["faq"], context: [], forwardedProps: {},
          ...job.context,
        },
        run_token: job.token,
        deadline: job.deadline ?? new Date(Date.now() + 5_000).toISOString(),
      };
      return reply(response, 200, { success: true, data });
    }
    const events = url.pathname.match(/^\/internal\/harness\/runs\/([^/]+)\/events$/);
    if (events) {
      const runID = decodeURIComponent(events[1]!);
      const eventsBody = JSON.parse(body);
      batches.push({ runID, token, events: eventsBody });
      if (options.events410) return reply(response, 410, { success: false, code: "RUN_GONE" });
      return reply(response, 200, { success: true, data: { stored: true } });
    }
    const status = url.pathname.match(/^\/internal\/harness\/runs\/([^/]+)$/);
    if (status) {
      statuses.push(status[1]!);
      return reply(response, options.status410 ? 410 : 200, options.status410
        ? { success: false, code: "RUN_GONE" }
        : { success: true, data: { status: "processing" } });
    }
    if (url.pathname === "/api/v1/agent/faq") {
      tools.push({ name: "faq", token, query: url.searchParams.get("q") ?? "", body });
      return reply(response, 200, { success: true, data: { sections: "FAQ with link" } });
    }
    if (url.pathname === "/api/v1/agent/places") {
      tools.push({ name: "search_places", token, query: url.search, body });
      return reply(response, 200, { success: true, data: { status: "ok", places: [] } });
    }
    if (url.pathname === "/api/v1/agent/draft-trip") {
      tools.push({ name: "draft_trip", token, query: "", body });
      return reply(response, 200, { success: true, data: { status: "needs_review", form: { kind: "trip_outline", questions: [] } } });
    }
    if (url.pathname === "/api/v1/agent/suggest-itinerary") {
      tools.push({ name: "suggest_itinerary", token, query: "", body });
      if (options.suggestOutcome) {
        const outcome = options.suggestOutcome(body);
        return reply(response, outcome.status, outcome.body);
      }
      return reply(response, 200, { success: true, data: { plans: ["solver-plan"] } });
    }
    reply(response, 404, { success: false });
  });
  await listen(server);
  const batchesFor = (runID: string) => batches.filter((batch) => batch.runID === runID).flatMap((batch) => batch.events);
  return {
    url: `http://127.0.0.1:${address(server).port}`,
    claims, batches, statuses, tools, pending, batchesFor,
    enqueue: (job: TestJob) => { queued.push(job); },
    close: () => new Promise<void>((resolve, reject) => server.close((error) => error ? reject(error) : resolve())),
  };
}

export const fakePI = fileURLToPath(new URL("../../test/fake-pi.mjs", import.meta.url));

export async function testConfig(apiUrl: string, overrides: Partial<HarnessConfig> = {}): Promise<HarnessConfig> {
  const cwd = await mkdtemp(join(tmpdir(), "harmotrek-harness-test-"));
  const systemPromptPath = join(cwd, "SYSTEM.md");
  const compactPromptPath = join(cwd, "COMPACT.md");
  await writeFile(systemPromptPath, "system");
  await writeFile(compactPromptPath, "compact");
  return {
    apiUrl, piCliPath: fakePI, extensionPath: "unused", agentDir: cwd,
    systemPromptPath, skillPaths: [], cwd,
    model: "fake", provider: "fake", runTimeoutMs: 2_000,
    flushIntervalMs: 10, cancelPollIntervalMs: 25, retryIntervalMs: 10,
    compactPromptPath, maxRunTokens: 100_000,
    httpTimeoutMs: 1_000, maxConcurrentRuns: 2, maxToolCalls: 8, askUserMaxQuestions: 3, debug: false,
    ...overrides,
  };
}

export async function waitFor(check: () => boolean | Promise<boolean>, message: string, timeoutMs = 3_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (await check()) return;
    await new Promise((resolve) => setTimeout(resolve, 10));
  }
  assert.fail(message);
}

export async function readLog(path: string): Promise<any[]> {
  const text = await readFile(path, "utf8").catch(() => "");
  return text.trim().split("\n").filter(Boolean).map((line) => JSON.parse(line));
}

export function logsFor(log: any[], token: string) {
  return log.filter((entry) => entry.token === token);
}

async function readBody(request: import("node:http").IncomingMessage) {
  const chunks: Buffer[] = [];
  for await (const chunk of request) chunks.push(Buffer.from(chunk));
  return Buffer.concat(chunks).toString("utf8");
}
function reply(response: import("node:http").ServerResponse, status: number, body: unknown) {
  response.writeHead(status).end(JSON.stringify(body));
}
function listen(server: Server) {
  return new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
}
function address(server: Server) {
  const value = server.address();
  assert.ok(value && typeof value === "object");
  return value;
}
