import assert from "node:assert/strict";
import { EventType } from "@ag-ui/core";
import { mkdtemp, readFile } from "node:fs/promises";
import { resolve } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import { serializeCompactionTranscript, summarizeWithPi, type CompactionRequest, type SummaryResult } from "../src/compaction.js";
import { HarnessRunner } from "../src/runner.js";
import { fakeGin, readLog, testConfig, waitFor, type TestJob } from "./helpers.js";

const usage = { input: 2, output: 3 };

function compactJob(id: string, maxInputTokens = 100_000): TestJob {
  const fold = [
    { id: "r1:asked", role: "user", content: "folded budget 1000000" },
    { id: "r1:answer", role: "assistant", content: "folded answer" },
  ];
  const recent = [
    { id: "r2:asked", role: "user", content: "recent budget 2000000" },
    { id: "r2:answer", role: "assistant", content: "recent answer" },
    { id: "r2:tool:1", role: "tool", toolCallId: "1", content: "x".repeat(2_100) },
  ];
  const latest = [{ id: "new", role: "user", content: "new question" }];
  return {
    id, token: `token-${id}`,
    context: {
      messages: [...recent, ...latest], trip_context: "trip block", context_summary: "old summary",
      context_summary_revision: 2, previous_summary: "old summary", fold, recent,
      last_folded_request_id: "r2", summary_max_tokens: 77, max_input_tokens: maxInputTokens,
    },
  };
}

function successfulSummary(request: CompactionRequest): SummaryResult {
  assert.equal(request.previousSummary, "old summary");
  assert.equal(request.summaryMaxTokens, 77);
  assert.equal(request.fold[0]?.role, "user");
  return { text: "new iterative summary", stopReason: "stop", usage };
}

test("Harness compacts only when Gin sends fold/previous_summary/recent", async () => {
  process.env.FAKE_PI_SCENARIO = "full";
  process.env.FAKE_PI_LOG = await import("node:fs/promises").then(async ({ mkdtemp }) => `${await mkdtemp("/tmp/t10-none-")}/log`);
  let calls = 0;
  const gin = await fakeGin([{ id: "run-no-compact", token: "token-no-compact" }]);
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token", async () => {
    calls += 1;
    return successfulSummary({} as CompactionRequest);
  });
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("run-no-compact").some((event) => event.type === EventType.RUN_FINISHED), "run did not finish");
    assert.equal(calls, 0);
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("one summary call emits CUSTOM context_summary before the agent uses the new summary", async () => {
  process.env.FAKE_PI_SCENARIO = "full";
  process.env.FAKE_PI_LOG = await import("node:fs/promises").then(async ({ mkdtemp }) => `${await mkdtemp("/tmp/t10-compact-")}/log`);
  let calls = 0;
  const gin = await fakeGin([compactJob("run-compact")]);
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token", async (request) => {
    calls += 1;
    return successfulSummary(request);
  });
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("run-compact").some((event) => event.type === EventType.RUN_FINISHED), "compacted run did not finish");
    assert.equal(calls, 1);
    const events = gin.batchesFor("run-compact");
    const customIndex = events.findIndex((event) => event.type === EventType.CUSTOM && event.name === "context_summary");
    assert.ok(customIndex >= 0, JSON.stringify(events));
    assert.ok(customIndex < events.findIndex((event) => event.type === EventType.RUN_STARTED));
    assert.deepEqual(events[customIndex]?.value, {
      summary: "new iterative summary", last_folded_request_id: "r2", base_revision: 2,
    });
    const log = await readLog(process.env.FAKE_PI_LOG!);
    const prompt = log.find((entry) => entry.record === "prompt")?.message ?? "";
    assert.ok(prompt.includes("new iterative summary"));
    assert.ok(prompt.indexOf("new iterative summary") < prompt.indexOf("recent budget 2000000"));
    assert.ok(prompt.indexOf("recent budget 2000000") < prompt.indexOf("new question"));
    assert.ok(!prompt.includes("folded budget 1000000"));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("a length-cut summary is discarded and the old summary plus hard-trimmed recent context runs", async () => {
  process.env.FAKE_PI_SCENARIO = "full";
  process.env.FAKE_PI_LOG = await import("node:fs/promises").then(async ({ mkdtemp }) => `${await mkdtemp("/tmp/t10-length-")}/log`);
  const gin = await fakeGin([compactJob("run-length", 40)]);
  let calls = 0;
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token", async () => {
    calls += 1;
    return { text: "PARTIAL SUMMARY MUST BE DISCARDED", stopReason: "length", usage };
  });
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("run-length").some((event) => event.type === EventType.RUN_FINISHED), "length fallback did not finish");
    assert.equal(calls, 1);
    assert.ok(!gin.batchesFor("run-length").some((event) => event.type === EventType.CUSTOM && event.name === "context_summary"));
    const log = await readLog(process.env.FAKE_PI_LOG!);
    const prompt = log.find((entry) => entry.record === "prompt")?.message ?? "";
    assert.ok(prompt.includes("old summary"));
    assert.ok(!prompt.includes("PARTIAL SUMMARY MUST BE DISCARDED"));
    assert.ok(!prompt.includes("recent budget 2000000"));
    assert.ok(prompt.includes("new question"));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("the summarizer uses COMPACT.md, no tools, one serialized transcript, and summary_max_tokens", async () => {
  const config = await testConfig("http://127.0.0.1:1");
  const job = compactJob("request-shape");
  const input = job.context!;
  let completions = 0;
  const result = await summarizeWithPi(config, {
    fold: input.fold as any, recent: input.recent as any,
    previousSummary: "old summary", summaryMaxTokens: 77,
  }, undefined, async (context: any, options: any) => {
    completions += 1;
    assert.equal(context.systemPrompt, "compact");
    assert.equal(context.messages.length, 1);
    assert.equal(context.tools, undefined);
    assert.match(context.messages[0].content[0].text, /\[User\]: folded budget 1000000/);
    assert.match(context.messages[0].content[0].text, /<previous-summary>\nold summary/);
    assert.equal(options.maxTokens, 77);
    assert.equal(options.toolChoice, "none");
    return { content: [{ type: "text", text: "summary" }], stopReason: "stop", usage };
  });
  assert.equal(completions, 1);
  assert.equal(result.text, "summary");
});

test("summary serialization labels roles and truncates tool results at 2000 characters", () => {
  const transcript = serializeCompactionTranscript([
    { id: "u", role: "user", content: "question" },
    { id: "a", role: "assistant", content: "answer", toolCalls: [{ id: "c", type: "function", function: { name: "faq", arguments: '{"q":"x"}' } }] },
    { id: "t", role: "tool", toolCallId: "c", content: "z".repeat(2_100) },
  ] as any);
  assert.match(transcript, /\[User\]: question/);
  assert.match(transcript, /\[Assistant\]: answer/);
  assert.match(transcript, /\[Assistant tool calls\]: faq\(q="x"\)/);
  assert.match(transcript, /\[Tool result\]:/);
  assert.match(transcript, /100 more characters truncated/);
});

test("fixed blocks over max_input_tokens never start an over-budget agent prompt", async () => {
  process.env.FAKE_PI_SCENARIO = "full";
  const gin = await fakeGin([compactJob("run-fixed-overflow", 1)]);
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token", async (request) => successfulSummary(request));
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("run-fixed-overflow").some((event) => event.type === EventType.RUN_ERROR), "fixed overflow did not fail");
    assert.match(gin.batchesFor("run-fixed-overflow").find((event) => event.type === EventType.RUN_ERROR)?.message ?? "", /max_input_tokens/);
    assert.ok(!gin.batchesFor("run-fixed-overflow").some((event) => event.type === EventType.RUN_FINISHED));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("a compacted check/solve run charges three repeated full inputs within max_run_tokens", async (t) => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const api = parse(await readFile(resolve(root, "../config/api/config.yaml"), "utf8")) as any;
  const harness = parse(await readFile(resolve(root, "../config/harness/config.yaml"), "utf8")) as any;
  const maxInputTokens = api.agent.context.max_input_tokens as number;
  const summaryMaxTokens = api.agent.context.summary_max_tokens as number;
  process.env.FAKE_PI_SCENARIO = "check_solve_usage";
  process.env.FAKE_PI_USAGE_INPUT = String(maxInputTokens);
  process.env.FAKE_PI_USAGE_OUTPUT = "128";
  process.env.FAKE_PI_LOG = `${await mkdtemp("/tmp/t10-three-turn-")}/log`;
  t.after(() => {
    delete process.env.FAKE_PI_USAGE_INPUT;
    delete process.env.FAKE_PI_USAGE_OUTPUT;
  });
  const job = compactJob("run-three-turn-sizing", maxInputTokens);
  job.context!.summary_max_tokens = summaryMaxTokens;
  const gin = await fakeGin([job]);
  const runner = new HarnessRunner(await testConfig(gin.url, { maxRunTokens: harness.max_run_tokens }), "service-token", async (request) => ({
    text: "new iterative summary", stopReason: "stop", usage: { input: 0, output: request.summaryMaxTokens },
  }));
  try {
    await runner.start();
    await waitFor(
      () => gin.batchesFor(job.id).some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR),
      "three-turn run did not reach a terminal event",
    );
    const events = gin.batchesFor(job.id);
    assert.ok(!events.some((event) => event.type === EventType.RUN_ERROR), JSON.stringify(events));
    assert.ok(events.some((event) => event.type === EventType.RUN_FINISHED), JSON.stringify(events));
    assert.deepEqual(
      events.filter((event) => event.type === EventType.TOOL_CALL_ARGS).map((event) => event.delta),
      ['{"check":true}', '{"check":false}'],
    );
    const assistantUsage = (await readLog(process.env.FAKE_PI_LOG!)).filter((entry) => entry.record === "assistant_usage");
    assert.equal(assistantUsage.length, 3);
    assert.deepEqual(assistantUsage.map((entry) => entry.usage.input), [maxInputTokens, maxInputTokens, maxInputTokens]);
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("max_run_tokens sums input and output across assistant usage events and emits the exact lỗi", async () => {
  process.env.FAKE_PI_SCENARIO = "usage_cap";
  const gin = await fakeGin([{ id: "run-token-cap", token: "token-cap" }]);
  const runner = new HarnessRunner(await testConfig(gin.url, { maxRunTokens: 101 }), "service-token");
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("run-token-cap").some((event) => event.type === EventType.RUN_ERROR), "token cap did not fail the run");
    const events = gin.batchesFor("run-token-cap");
    assert.equal(events.find((event) => event.type === EventType.RUN_ERROR)?.message, "Trợ lý đã dùng hết giới hạn cho yêu cầu này.");
    assert.ok(!events.some((event) => event.type === EventType.RUN_FINISHED));
  } finally {
    await runner.stop();
    await gin.close();
  }
});
