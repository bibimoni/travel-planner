#!/usr/bin/env node
// Test double for Pi 1.7.0's stdout JSONL protocol; real process control stays with RpcClient.
import { appendFileSync } from "node:fs";
import { createInterface } from "node:readline";

const scenario = process.env.FAKE_PI_SCENARIO ?? "full";
const logFile = process.env.FAKE_PI_LOG;
const token = process.env.AGENT_RUN_TOKEN ?? "";
const delay = Number(process.env.FAKE_PI_DELAY_MS ?? 0);

function log(record) {
  if (logFile) appendFileSync(logFile, `${JSON.stringify({ ...record, token })}\n`);
}
function emit(record) {
  process.stdout.write(`${JSON.stringify(record)}\n`);
}
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

log({ record: "start", scenario, argv: process.argv.slice(2), serviceToken: "HARNESS_SERVICE_TOKEN" in process.env });
process.on("exit", () => log({ record: "exit" }));
process.on("SIGTERM", () => {
  log({ record: "killed", scenario });
  process.exit(0);
});

const reader = createInterface({ input: process.stdin, crlfDelay: Infinity });
reader.on("line", async (line) => {
  const command = JSON.parse(line);
  if (command.type !== "prompt") {
    emit({ id: command.id, type: "response", command: command.type, success: true, data: {} });
    return;
  }
  log({ record: "prompt", message: command.message });
  emit({ id: command.id, type: "response", command: "prompt", success: true, data: { disposition: scenario === "handled" ? "handled" : "started" } });
  if (scenario === "handled") return;
  if (delay) await sleep(delay);
  run();
});

process.stdin.on("end", () => process.exit(0));

function assistant(parts, usage = { input: 0, output: 0 }) {
  return { role: "assistant", content: parts, stopReason: "stop", usage, timestamp: Date.now() };
}
function update(value) {
  emit({ type: "message_update", usage: {}, assistantMessageEvent: value });
}
function text(content, usage) {
  log({ record: "assistant_usage", usage });
  emit({ type: "message_start", message: assistant([], usage) });
  update({ type: "text_start", contentIndex: 0 });
  update({ type: "text_delta", contentIndex: 0, delta: content });
  update({ type: "text_end", contentIndex: 0, content });
  emit({ type: "message_end", message: assistant([{ type: "text", text: content }], usage) });
}

function run() {
  emit({ type: "agent_start" });
  emit({ type: "turn_start" });
  if (scenario === "error") {
    text("partial");
    update({ type: "error", reason: "error", error: "model failed" });
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    emit({ type: "agent_end", messages: [], willRetry: false });
    emit({ type: "agent_settled", aborted: false });
    return;
  }
  if (scenario === "usage_cap") {
    text("first usage turn", { input: 60, output: 40 });
    text("second usage turn", { input: 1, output: 1 });
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    emit({ type: "agent_end", messages: [], willRetry: false });
    emit({ type: "agent_settled", aborted: false });
    return;
  }
  if (scenario === "check_solve_usage") {
    const usage = {
      input: Number(process.env.FAKE_PI_USAGE_INPUT),
      output: Number(process.env.FAKE_PI_USAGE_OUTPUT),
    };
    const suggest = (id, check) => {
      const args = { check };
      update({ type: "toolcall_start", contentIndex: 1, id, toolName: "suggest_itinerary" });
      update({ type: "toolcall_delta", contentIndex: 1, delta: JSON.stringify(args) });
      update({ type: "toolcall_end", contentIndex: 1, toolCall: { id, name: "suggest_itinerary", arguments: args } });
      emit({ type: "tool_execution_start", toolCallId: id, toolName: "suggest_itinerary", args });
      emit({
        type: "tool_execution_end", toolCallId: id, toolName: "suggest_itinerary",
        result: { content: [{ type: "text", text: "solver-plan" }], details: {} },
        isError: false, durationMs: 1,
      });
    };
    text("Checking the itinerary.", usage);
    suggest("check-1", true);
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    emit({ type: "turn_start" });
    text("Solving the itinerary.", usage);
    suggest("solve-1", false);
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    emit({ type: "turn_start" });
    text("The checked itinerary is ready.", usage);
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    emit({ type: "agent_end", messages: [], willRetry: false });
    emit({ type: "agent_settled", aborted: false });
    return;
  }
  if (scenario === "quiet" || scenario === "token") {
    text(scenario === "token" ? `answer:${token}` : "still working");
    if (scenario === "quiet") return;
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    emit({ type: "agent_end", messages: [], willRetry: false });
    emit({ type: "agent_settled", aborted: false });
    return;
  }
  if (scenario === "ask_user") {
    const args = { questions: [{ id: "budget", prompt: "Ngân sách?", type: "vnd", required: true }] };
    update({ type: "toolcall_start", contentIndex: 1, id: "question-1", toolName: "ask_user" });
    update({ type: "toolcall_delta", contentIndex: 1, delta: JSON.stringify(args) });
    update({ type: "toolcall_end", contentIndex: 1, toolCall: { id: "question-1", name: "ask_user", arguments: args } });
    emit({ type: "tool_execution_start", toolCallId: "question-1", toolName: "ask_user", args });
    emit({
      type: "tool_execution_end", toolCallId: "question-1", toolName: "ask_user",
      result: { content: [{ type: "text", text: '{"status":"pending"}' }], details: { status: "pending" } },
      isError: false, durationMs: 1,
    });
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    update({ type: "error", reason: "error", error: "Request aborted" });
    emit({ type: "message_end", message: { ...assistant([]), stopReason: "error", errorMessage: "Request aborted" } });
    emit({ type: "agent_end", messages: [], willRetry: false });
    emit({ type: "agent_settled", aborted: true });
    return;
  }
  if (scenario === "ask_user_rejected_cancel") {
    const args = { questions: [{ id: "days", prompt: "Số ngày?", type: "integer" }] };
    update({ type: "toolcall_start", contentIndex: 1, id: "rejected-question", toolName: "ask_user" });
    update({ type: "toolcall_end", contentIndex: 1, toolCall: { id: "rejected-question", name: "ask_user", arguments: args } });
    emit({ type: "tool_execution_start", toolCallId: "rejected-question", toolName: "ask_user", args });
    emit({
      type: "tool_execution_end", toolCallId: "rejected-question", toolName: "ask_user",
      result: { content: [{ type: "text", text: '{"status":"error","message":"rejected"}' }], details: { status: "error" } },
      isError: true, durationMs: 1,
    });
    emit({ type: "turn_end", message: assistant([]), toolResults: [] });
    update({ type: "error", reason: "error", error: "Request aborted" });
    emit({ type: "message_end", message: { ...assistant([]), stopReason: "error", errorMessage: "Request aborted" } });
    emit({ type: "agent_end", messages: [], willRetry: false });
    emit({ type: "agent_settled", aborted: true });
    return;
  }
  text("FAQ answer");
  update({ type: "toolcall_start", contentIndex: 1, id: "call-1", toolName: "faq" });
  update({ type: "toolcall_delta", contentIndex: 1, delta: '{"q":"' });
  update({ type: "toolcall_delta", contentIndex: 1, delta: 'giữ"}' });
  update({ type: "toolcall_end", contentIndex: 1, toolCall: { id: "call-1", name: "faq", arguments: { q: "giữ" } } });
  emit({ type: "tool_execution_start", toolCallId: "call-1", toolName: "faq", args: { q: "giữ" } });
  emit({
    type: "tool_execution_end",
    toolCallId: "call-1",
    toolName: "faq",
    result: { content: [{ type: "text", text: "https://harmotrek.local/faq#giu" }], details: {} },
    isError: false,
    durationMs: 1,
  });
  if (scenario === "toolcap") {
    update({ type: "toolcall_start", contentIndex: 2, id: "call-2", toolName: "ask_user" });
    update({ type: "toolcall_end", contentIndex: 2, toolCall: { id: "call-2", name: "ask_user", arguments: { questions: [] } } });
    emit({ type: "tool_execution_start", toolCallId: "call-2", toolName: "ask_user", args: { questions: [] } });
  }
  emit({ type: "turn_end", message: assistant([]), toolResults: [] });
  emit({ type: "agent_end", messages: [], willRetry: false });
  emit({ type: "agent_settled", aborted: false });
}
