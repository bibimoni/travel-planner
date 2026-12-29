import assert from "node:assert/strict";
import { EventType } from "@ag-ui/core";
import { mkdtemp } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { HarnessRunner, takeServiceToken } from "../src/runner.js";
import { fakeGin, logsFor, readLog, testConfig, waitFor, type TestJob } from "./helpers.js";

const piLog = async () => join(await mkdtemp(join(tmpdir(), "fake-pi-log-")), "events.jsonl");

function job(id: string, token: string, extra: Partial<TestJob> = {}): TestJob {
  return { id, token, ...extra };
}
function types(events: any[]) {
  return events.map((event) => event.type);
}

test("fake Pi lifecycle, history, and run errors reach Gin", async (t) => {
  await t.test("full lifecycle and RunAgentInput history", async () => {
    process.env.FAKE_PI_SCENARIO = "full";
    process.env.FAKE_PI_LOG = await piLog();
    const gin = await fakeGin([job("run-full", "token-full", {
      messages: [
        { id: "u1", role: "user", content: "private earlier question" },
        { id: "a1", role: "assistant", content: "private earlier answer" },
        { id: "u2", role: "user", content: "latest question" },
      ],
    })]);
    const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
    try {
      await runner.start();
      await waitFor(() => types(gin.batchesFor("run-full")).includes(EventType.RUN_FINISHED), "full run never finished");
      assert.deepEqual(types(gin.batchesFor("run-full")), [
        EventType.RUN_STARTED, EventType.STEP_STARTED,
        EventType.TEXT_MESSAGE_START, EventType.TEXT_MESSAGE_CONTENT, EventType.TEXT_MESSAGE_END,
        EventType.TOOL_CALL_START, EventType.TOOL_CALL_ARGS, EventType.TOOL_CALL_ARGS, EventType.TOOL_CALL_END,
        EventType.TOOL_CALL_RESULT, EventType.STEP_FINISHED, EventType.RUN_FINISHED,
      ]);
      const log = await readLog(process.env.FAKE_PI_LOG!);
      assert.match(log.find((entry) => entry.record === "prompt")?.message ?? "", /private earlier question[\s\S]*private earlier answer[\s\S]*latest question/);
      assert.ok(gin.claims.length > 1, "a free slot keeps claiming after 204");
      assert.ok(gin.claims.every((token) => token === "service-token"));
    } finally {
      await runner.stop();
      await gin.close();
    }
  });

  await t.test("model error produces RUN_ERROR, never a successful finish", async () => {
    process.env.FAKE_PI_SCENARIO = "error";
    process.env.FAKE_PI_LOG = await piLog();
    const gin = await fakeGin([job("run-error", "token-error")]);
    const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
    try {
      await runner.start();
      await waitFor(() => types(gin.batchesFor("run-error")).includes(EventType.RUN_ERROR), "run error was not posted");
      const events = gin.batchesFor("run-error");
      assert.ok(types(events).includes(EventType.RUN_STARTED));
      assert.ok(!types(events).includes(EventType.RUN_FINISHED));
      assert.equal(events.find((event) => event.type === EventType.RUN_ERROR)?.message, "Đã có lỗi xảy ra, vui lòng thử lại.");
    } finally {
      await runner.stop();
      await gin.close();
    }
  });
});

test("410 on an event post kills the Pi child without a terminal event", async () => {
  process.env.FAKE_PI_SCENARIO = "quiet";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-gone", "token-gone")], { events410: true });
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
  try {
    await runner.start();
    await waitFor(async () => (await readLog(process.env.FAKE_PI_LOG!)).some((entry) => entry.record === "killed" && entry.token === "token-gone"), "410 did not kill Pi");
    await new Promise((resolve) => setTimeout(resolve, 60));
    assert.ok(!types(gin.batchesFor("run-gone")).includes(EventType.RUN_FINISHED));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("a 410 cancel-status poll kills a quiet Pi child", async () => {
  process.env.FAKE_PI_SCENARIO = "quiet";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-poll", "token-poll")], { status410: true });
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
  try {
    await runner.start();
    await waitFor(async () => (await readLog(process.env.FAKE_PI_LOG!)).some((entry) => entry.record === "killed" && entry.token === "token-poll"), "cancel poll did not kill Pi");
    assert.ok(gin.statuses.includes("run-poll"));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("the claim deadline kills a quiet child and emits RUN_ERROR", async () => {
  process.env.FAKE_PI_SCENARIO = "quiet";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-timeout", "token-timeout", { deadline: new Date(Date.now() + 150).toISOString() })]);
  const runner = new HarnessRunner(await testConfig(gin.url, { runTimeoutMs: 5_000 }), "service-token");
  try {
    const started = Date.now();
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-timeout")).includes(EventType.RUN_ERROR), "deadline emitted no error");
    assert.ok(Date.now() - started < 1_500, "the run ignored its deadline");
    assert.ok(logsFor(await readLog(process.env.FAKE_PI_LOG!), "token-timeout").some((entry) => entry.record === "killed"));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("two concurrent runs keep each run token and answer isolated", async () => {
  process.env.FAKE_PI_SCENARIO = "token";
  process.env.FAKE_PI_DELAY_MS = "150";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-A", "token-A"), job("run-B", "token-B")]);
  const runner = new HarnessRunner(await testConfig(gin.url, { maxConcurrentRuns: 2 }), "service-token");
  try {
    await runner.start();
    await waitFor(() => ["run-A", "run-B"].every((id) => types(gin.batchesFor(id)).includes(EventType.RUN_FINISHED)), "concurrent runs did not finish");
    const log = await readLog(process.env.FAKE_PI_LOG!);
    const a = logsFor(log, "token-A");
    const b = logsFor(log, "token-B");
    assert.ok(a.some((entry) => entry.record === "start"));
    assert.ok(b.some((entry) => entry.record === "start"));
    assert.ok(types(gin.batchesFor("run-A")).includes(EventType.RUN_FINISHED));
    const textA = gin.batchesFor("run-A").filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
    const textB = gin.batchesFor("run-B").filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
    assert.equal(textA, "answer:token-A");
    assert.equal(textB, "answer:token-B");
    assert.ok(!textA.includes("token-B") && !textB.includes("token-A"));
    assert.ok(log[0]?.record === "start" && log[1]?.record === "start", "the second child did not start concurrently");
  } finally {
    delete process.env.FAKE_PI_DELAY_MS;
    await runner.stop();
    await gin.close();
  }
});

test("max_concurrent_runs prevents claiming a second run until the first exits", async () => {
  process.env.FAKE_PI_SCENARIO = "token";
  process.env.FAKE_PI_DELAY_MS = "150";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-cap-A", "token-cap-A"), job("run-cap-B", "token-cap-B")]);
  const runner = new HarnessRunner(await testConfig(gin.url, { maxConcurrentRuns: 1 }), "service-token");
  try {
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-cap-B")).includes(EventType.RUN_FINISHED), "serialized runs did not finish");
    const log = await readLog(process.env.FAKE_PI_LOG!);
    const firstExit = log.findIndex((entry) => entry.record === "exit" && entry.token === "token-cap-A");
    const secondStart = log.findIndex((entry) => entry.record === "start" && entry.token === "token-cap-B");
    assert.ok(firstExit >= 0 && secondStart > firstExit, "a second child started before a slot was free");
    assert.equal(log.filter((entry) => entry.record === "prompt" && entry.message.includes("run-cap-A")).length, 1);
  } finally {
    delete process.env.FAKE_PI_DELAY_MS;
    await runner.stop();
    await gin.close();
  }
});

test("a handled prompt without an agent run still ends with RUN_ERROR", async () => {
  process.env.FAKE_PI_SCENARIO = "handled";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-handled", "token-handled")]);
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
  try {
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-handled")).includes(EventType.RUN_ERROR), "a handled prompt left the run open");
    assert.ok(!types(gin.batchesFor("run-handled")).includes(EventType.RUN_FINISHED));
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("ask_user emits its form call and its expected abort finishes cleanly", async () => {
  process.env.FAKE_PI_SCENARIO = "ask_user";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-question", "token-question")]);
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
  try {
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-question")).includes(EventType.RUN_FINISHED), "ask_user did not finish cleanly");
    const events = gin.batchesFor("run-question");
    assert.ok(!types(events).includes(EventType.RUN_ERROR), JSON.stringify(events));
    assert.equal(events.find((event) => event.type === EventType.TOOL_CALL_START)?.toolCallName, "ask_user");
    assert.equal(events.find((event) => event.type === EventType.TOOL_CALL_ARGS)?.delta, '{"questions":[{"id":"budget","prompt":"Ngân sách?","type":"vnd","required":true}]}');
    assert.ok(types(events).includes(EventType.TOOL_CALL_END));
    assert.ok(!types(events).includes("ui_prompt_start"), "ask_user must not open a blocking Pi dialog");
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("a rejected ask_user never hides a later real cancel as RUN_FINISHED", async () => {
  process.env.FAKE_PI_SCENARIO = "ask_user_rejected_cancel";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-rejected-question", "token-rejected-question")]);
  const runner = new HarnessRunner(await testConfig(gin.url), "service-token");
  try {
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-rejected-question")).includes(EventType.RUN_ERROR), "the real cancel was hidden");
    const events = gin.batchesFor("run-rejected-question");
    assert.ok(!types(events).includes(EventType.RUN_FINISHED), JSON.stringify(events));
    assert.equal(events.find((event) => event.type === EventType.RUN_ERROR)?.message, "Đã có lỗi xảy ra, vui lòng thử lại.");
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("max_tool_calls stops runaway tool use with RUN_ERROR", async () => {
  process.env.FAKE_PI_SCENARIO = "toolcap";
  process.env.FAKE_PI_LOG = await piLog();
  const gin = await fakeGin([job("run-toolcap", "token-toolcap")]);
  const runner = new HarnessRunner(await testConfig(gin.url, { maxToolCalls: 1 }), "service-token");
  try {
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-toolcap")).includes(EventType.RUN_ERROR), "tool cap did not stop the run");
    const error = gin.batchesFor("run-toolcap").find((event) => event.type === EventType.RUN_ERROR);
    assert.match(error?.message ?? "", /tool calls|limit/i);
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("a Pi process gets only its own run and no way to run code", async () => {
  process.env.FAKE_PI_SCENARIO = "full";
  process.env.FAKE_PI_LOG = await piLog();
  process.env.HARNESS_SERVICE_TOKEN = "service-token";
  const serviceToken = takeServiceToken();
  assert.equal(serviceToken, "service-token");
  assert.equal(process.env.HARNESS_SERVICE_TOKEN, undefined);
  const gin = await fakeGin([job("run-isolated", "token-isolated")]);
  const config = await testConfig(gin.url);
  const runner = new HarnessRunner(config, serviceToken);
  try {
    await runner.start();
    await waitFor(() => types(gin.batchesFor("run-isolated")).includes(EventType.RUN_FINISHED), "run never finished");
    const start = (await readLog(process.env.FAKE_PI_LOG!)).find((entry) => entry.record === "start");
    assert.equal(start.serviceToken, false, "the Harness service token must not reach Pi");
    assert.equal(start.token, "token-isolated");
    for (const flag of ["--no-session", "--no-builtin-tools", "--no-extensions", "--no-mcp", "--no-context-files"]) {
      assert.ok(start.argv.includes(flag), `Pi must start with ${flag}`);
    }
    const extensions = start.argv.flatMap((arg: string, i: number) => arg === "-e" ? [start.argv[i + 1]] : []);
    assert.deepEqual(extensions, [config.extensionPath], "the Gin tools are Pi's only extension");
  } finally {
    await runner.stop();
    await gin.close();
  }
});
