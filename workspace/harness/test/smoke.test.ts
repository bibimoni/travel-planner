import assert from "node:assert/strict";
import { EventType } from "@ag-ui/core";
import { resolve } from "node:path";
import test from "node:test";
import { loadConfig } from "../src/config.js";
import { HarnessRunner } from "../src/runner.js";
import { materializeAgentDir } from "../src/models.js";
import { fakeGin, waitFor } from "./helpers.js";

const optedIn = process.env.HARNESS_LLM_SMOKE === "1" && Boolean(process.env.LLM_API_KEY);

test("real LLM free question runs end to end through Gin", { skip: !optedIn, timeout: 150_000 }, async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const config = await loadConfig(resolve(root, "../config/harness/config.yaml"));
  const gin = await fakeGin([{ id: "real-llm-run", token: "real-llm-run-token", deadline: new Date(Date.now() + 140_000).toISOString(), messages: [
    { id: "question", role: "user", content: "Chào HarmoTrek. Trả lời đúng một câu: Bạn giúp gì khi lên kế hoạch chuyến đi?" },
  ] }]);
  config.apiUrl = gin.url;
  config.piCliPath = resolve(root, "node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js");
  config.extensionPath = resolve(root, "dist/src/gin-tools.js");
  config.agentDir = resolve(root, "../config/harness");
  config.systemPromptPath = resolve(root, "../config/harness/SYSTEM.md");
  config.skillPaths = ["faq", "suggest-itinerary"].map((name) => resolve(root, `../config/harness/skills/${name}`));
  config.cwd = root;
  config.agentDir = await materializeAgentDir(config.agentDir);
  const runner = new HarnessRunner(config, "service-token");
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("real-llm-run").some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR), "real LLM did not finish", 140_000);
    const events = gin.batchesFor("real-llm-run");
    const transcript = events.filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
    assert.ok(!events.some((event) => event.type === EventType.RUN_ERROR), JSON.stringify(events));
    assert.ok(transcript.trim().length > 0, "the model returned an empty answer");
    console.log(`REAL_LLM_TRANSCRIPT: ${transcript}`);
  } finally {
    await runner.stop();
    await gin.close();
  }
});

test("real LLM missing budget uses one vnd form then resumes the solver with its answer", { skip: !optedIn, timeout: 300_000 }, async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const config = await loadConfig(resolve(root, "../config/harness/config.yaml"));
  const originalQuestion = { id: "question", role: "user", content: "lên lịch 2 ngày" };
  const gin = await fakeGin([{ id: "real-llm-budget-run", token: "real-llm-budget-token", deadline: new Date(Date.now() + 140_000).toISOString(), messages: [originalQuestion] }], {
    // The dated-trip fixture defaults start_date, so budget is the only missing field.
    suggestOutcome: (raw) => {
      const args = JSON.parse(raw);
      if (args.check === true && args.days === 2 && args.budget_vnd === undefined) {
        return { status: 200, body: { success: true, data: {
          status: "needs_input",
          missing: [{ field: "budget_vnd", question: "Ngân sách cho chuyến đi là bao nhiêu VND?", type: "vnd", min: 1 }],
          known: { days: 2, start_date: "2026-12-20" },
        } } };
      }
      if (args.check === true && args.days === 2 && args.budget_vnd === 2_000_000) {
        return { status: 200, body: { success: true, data: {
          status: "ready", input: { days: 2, start_date: "2026-12-20", budget_vnd: 2_000_000, must_visit: [], avoid: [] },
        } } };
      }
      if (args.check === false && args.days === 2 && args.budget_vnd === 2_000_000) {
        return { status: 200, body: { success: true, data: { status: "ok", plans: [{ plan_id: "real-budget-plan", days: [] }] } } };
      }
      return { status: 500, body: { success: false, code: "UNEXPECTED_TOOL_CALL", message: `Unexpected tool arguments: ${raw}` } };
    },
  });
  config.apiUrl = gin.url;
  config.piCliPath = resolve(root, "node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js");
  config.extensionPath = resolve(root, "dist/src/gin-tools.js");
  config.agentDir = resolve(root, "../config/harness");
  config.systemPromptPath = resolve(root, "../config/harness/SYSTEM.md");
  config.skillPaths = ["faq", "suggest-itinerary"].map((name) => resolve(root, `../config/harness/skills/${name}`));
  config.cwd = root;
  config.agentDir = await materializeAgentDir(config.agentDir);
  const runner = new HarnessRunner(config, "service-token");
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("real-llm-budget-run").some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR), "real LLM planning question did not finish", 140_000);
    const firstEvents = gin.batchesFor("real-llm-budget-run");
    assert.ok(!firstEvents.some((event) => event.type === EventType.RUN_ERROR), JSON.stringify(firstEvents));
    const starts = firstEvents.filter((event) => event.type === EventType.TOOL_CALL_START && event.toolCallName === "ask_user");
    assert.equal(starts.length, 1);
    const toolCallId = starts[0].toolCallId as string;
    const rawArguments = firstEvents.filter((event) => event.type === EventType.TOOL_CALL_ARGS && event.toolCallId === toolCallId).map((event) => event.delta).join("");
    const ask = JSON.parse(rawArguments) as { questions: Array<{ id: string; prompt: string; type: string; required?: boolean; min?: number }> };
    assert.equal(ask.questions.length, 1);
    assert.equal(ask.questions[0]?.id, "budget_vnd");
    assert.equal(ask.questions[0]?.type, "vnd");
    assert.equal(ask.questions[0]?.required, true);
    assert.equal(ask.questions[0]?.min, 1);
    assert.match(ask.questions[0]?.prompt ?? "", /ngân sách/i);
    const firstTranscript = firstEvents.filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
    assert.equal(firstTranscript.trim(), "", "the typed question must not be repeated as a prose turn");
    const firstCalls = gin.tools.filter((call) => call.name === "suggest_itinerary");
    assert.equal(firstCalls.length, 1, "needs_input must stop the first run after one check and one ask_user");

    const toolAnswer = { answers: { budget_vnd: 2_000_000 }, skipped: [] };
    const answerHistory = [
      originalQuestion,
      { id: "assistant-question", role: "assistant", content: "", toolCalls: [{ id: toolCallId, type: "function", function: { name: "ask_user", arguments: rawArguments } }] },
      { id: "budget-answer", role: "tool", toolCallId, content: JSON.stringify(toolAnswer) },
    ];
    gin.enqueue({ id: "real-llm-answer-run", token: "real-llm-answer-token", deadline: new Date(Date.now() + 140_000).toISOString(), messages: answerHistory });
    await waitFor(() => gin.batchesFor("real-llm-answer-run").some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR), "the answered run did not finish", 140_000);
    const secondEvents = gin.batchesFor("real-llm-answer-run");
    assert.ok(!secondEvents.some((event) => event.type === EventType.RUN_ERROR), JSON.stringify(secondEvents));
    assert.ok(!secondEvents.some((event) => event.type === EventType.TOOL_CALL_START && event.toolCallName === "ask_user"), "the answer must satisfy the only missing field");
    const calls = gin.tools.filter((call) => call.name === "suggest_itinerary").map((call) => JSON.parse(call.body));
    assert.ok(calls.some((call) => call.check === false && call.budget_vnd === 2_000_000), JSON.stringify(calls));
    const finalTranscript = secondEvents.filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
    console.log(`REAL_LLM_ASK_USER_ARGS: ${rawArguments}`);
    console.log(`REAL_LLM_ANSWER_HISTORY: ${JSON.stringify(answerHistory)}`);
    console.log(`REAL_LLM_PLANNING_TOOL_CALLS: ${JSON.stringify(calls)}`);
    console.log(`REAL_LLM_FINAL_TRANSCRIPT: ${finalTranscript}`);
  } finally {
    await runner.stop();
    await gin.close();
  }
});
