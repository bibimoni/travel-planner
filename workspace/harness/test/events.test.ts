import assert from "node:assert/strict";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { EventType } from "@ag-ui/core";
import { EventTranslator } from "../src/events.js";
import { historyPrompt } from "../src/history.js";
import { callGinTool } from "../src/gin.js";
import { loadConfig } from "../src/config.js";
import { fakeGin } from "./helpers.js";

const ids = { threadId: "thread", runId: "run" };

test("Pi JSONL becomes a complete ordered AG-UI stream", () => {
  const translator = new EventTranslator(ids, 8);
  const translate = (event: any) => translator.translate(event);
  const output: any[] = [
    ...translate({ type: "agent_start" }),
    ...translate({ type: "turn_start" }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "text_start", contentIndex: 0 } }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "text_delta", contentIndex: 0, delta: "Xin " } }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "text_delta", contentIndex: 0, delta: "chào" } }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "text_end", contentIndex: 0, content: "Xin chào" } }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "toolcall_start", contentIndex: 1, id: "call-1", toolName: "faq" } }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "toolcall_delta", contentIndex: 1, delta: '{"q":"giữ"}' } }),
    ...translate({ type: "message_update", assistantMessageEvent: { type: "toolcall_end", contentIndex: 1 } }),
    ...translate({
      type: "tool_execution_end", toolCallId: "call-1", toolName: "faq", isError: false,
      result: { content: [{ type: "text", text: "https://harmotrek.local/faq" }] },
    }),
    ...translate({ type: "turn_end" }),
    ...translate({ type: "agent_settled", aborted: false }),
  ];
  assert.deepEqual(output.map((event) => event.type), [
    EventType.RUN_STARTED, EventType.STEP_STARTED,
    EventType.TEXT_MESSAGE_START, EventType.TEXT_MESSAGE_CONTENT, EventType.TEXT_MESSAGE_CONTENT, EventType.TEXT_MESSAGE_END,
    EventType.TOOL_CALL_START, EventType.TOOL_CALL_ARGS, EventType.TOOL_CALL_END,
    EventType.TOOL_CALL_RESULT, EventType.STEP_FINISHED, EventType.RUN_FINISHED,
  ]);
  assert.equal(output[2]?.messageId, "run:message:0:0");
  assert.equal(output[3]?.delta, "Xin ");
  assert.equal(output[9]?.content, "https://harmotrek.local/faq");
});

test("run errors start the run when necessary and suppress RUN_FINISHED", () => {
  const translator = new EventTranslator(ids, 8);
  const translate = (event: any) => translator.translate(event);
  const output: any[] = [
    ...translate({ type: "message_update", assistantMessageEvent: { type: "error", error: "provider down" } }),
    ...translate({ type: "agent_settled", aborted: false }),
  ];
  assert.deepEqual(output.map((event) => event.type), [EventType.RUN_STARTED, EventType.RUN_ERROR]);
  assert.equal(output[1]?.message, "Đã có lỗi xảy ra, vui lòng thử lại.");
});

test("a suggest_itinerary review form ends the paused run as finished, not cancelled", () => {
  const settle = (details: unknown) => {
    const translator = new EventTranslator(ids, 8);
    translator.translate({
      type: "tool_execution_end", toolCallId: "s1", toolName: "suggest_itinerary", isError: false,
      result: { content: [{ type: "text", text: JSON.stringify(details) }], details },
    } as any);
    return translator.translate({ type: "agent_settled", aborted: true } as any).at(-1)?.type;
  };
  assert.equal(settle({ status: "needs_review", form: { kind: "plan_parameters", questions: [] } }), EventType.RUN_FINISHED);
  assert.equal(settle({ status: "ready", input: {} }), EventType.RUN_ERROR);
});

test("history preserves all earlier user and assistant turns in the Pi prompt", () => {
  const prompt = historyPrompt([
    { id: "u1", role: "user", content: "Câu hỏi cũ" },
    { id: "a1", role: "assistant", content: "earlier answer" },
    { id: "u2", role: "user", content: "Câu hỏi mới" },
  ]);
  assert.ok(prompt.indexOf("Câu hỏi cũ") < prompt.indexOf("earlier answer"));
  assert.ok(prompt.indexOf("earlier answer") < prompt.indexOf("Câu hỏi mới"));
  assert.match(prompt, /Thành viên/);
  assert.match(prompt, /Trợ lý/);
});

test("the mounted Harness config parses all durations and limits", async () => {
  const config = await loadConfig(fileURLToPath(new URL("../../../config/harness/config.yaml", import.meta.url)));
  assert.equal(config.model, "kimi-k3.1-pro");
  assert.equal(config.runTimeoutMs, 300_000);
  assert.equal(config.flushIntervalMs, 50);
  assert.equal(config.cancelPollIntervalMs, 1_000);
  assert.equal(config.httpTimeoutMs, 70_000);
  assert.equal(config.maxConcurrentRuns, 10);
  assert.equal(config.maxToolCalls, 20);
  assert.equal((config as typeof config & { askUserMaxQuestions?: number }).askUserMaxQuestions, 64);
  assert.equal(config.skillPaths.length, 2);
});

test("history preserves assistant tool calls and their typed tool answers", () => {
  const prompt = historyPrompt([
    { id: "u1", role: "user", content: "lên lịch 2 ngày" },
    {
      id: "a1", role: "assistant", content: "",
      toolCalls: [{ id: "question-1", type: "function", function: { name: "ask_user", arguments: '{"questions":[{"id":"budget","type":"vnd"}]}' } }],
    },
    { id: "t1", role: "tool", toolCallId: "question-1", content: '{"answers":{"budget":2000000},"skipped":[]}' },
  ]);
  assert.match(prompt, /question-1/);
  assert.match(prompt, /ask_user/);
  assert.match(prompt, /"budget":2000000/);
  assert.match(prompt, /Công cụ/);
});

test("Gin tools use only this run token and return the service data", async () => {
  const gin = await fakeGin([]);
  try {
    const faq = await callGinTool(gin.url, "run-token-A", "faq", { q: "giữ phương án" }, 1_000);
    const plans = await callGinTool(gin.url, "run-token-A", "suggest_itinerary", { days: 2 }, 1_000);
    await callGinTool(gin.url, "run-token-A", "search_places", { q: "biển & hải sản", category: "restaurant" }, 1_000);
    const search = new URLSearchParams(gin.tools.at(-1)!.query);
    assert.deepEqual([search.get("q"), search.get("category"), search.has("destination")], ["biển & hải sản", "restaurant", false]);
    await callGinTool(gin.url, "run-token-A", "draft_trip", { stays: [{ destination: "Hà Nội", days: 3 }] }, 1_000);
    assert.deepEqual(JSON.parse(gin.tools.at(-1)?.body ?? "{}"), { stays: [{ destination: "Hà Nội", days: 3 }] });
    assert.deepEqual(faq, { sections: "FAQ with link" });
    assert.deepEqual(plans, { plans: ["solver-plan"] });
    assert.equal(gin.tools[0]?.token, "run-token-A");
    assert.equal(gin.tools[0]?.query, "giữ phương án");
    assert.equal(gin.tools[1]?.token, "run-token-A");
    assert.deepEqual(JSON.parse(gin.tools[1]?.body ?? "{}"), { days: 2 });
  } finally {
    await gin.close();
  }
});

// Pi words the abort differently when the next model call had not begun to stream yet.
test("stopping a run for its form is never a run error, however the abort is worded", () => {
  const translator = new EventTranslator(ids, 8);
  const translate = (event: any) => translator.translate(event);
  translate({
    type: "tool_execution_end", toolCallId: "s1", toolName: "suggest_itinerary", isError: false,
    result: { content: [{ type: "text", text: "{}" }], details: { status: "needs_review", form: { questions: [] } } },
  });
  const output = [
    ...translate({ type: "message_update", assistantMessageEvent: { type: "error", error: "This operation was aborted" } }),
    ...translate({ type: "message_end", message: { role: "assistant", stopReason: "error", errorMessage: "This operation was aborted" } }),
    ...translate({ type: "agent_settled", aborted: true }),
  ];
  assert.deepEqual(output.map((event) => event.type), [EventType.RUN_STARTED, EventType.RUN_FINISHED]);
});
