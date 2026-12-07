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

test("real LLM lên lịch 2 ngày asks only for the missing budget", { skip: !optedIn, timeout: 150_000 }, async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const config = await loadConfig(resolve(root, "../config/harness/config.yaml"));
  const gin = await fakeGin([{ id: "real-llm-budget-run", token: "real-llm-budget-token", deadline: new Date(Date.now() + 140_000).toISOString(), messages: [
    { id: "question", role: "user", content: "lên lịch 2 ngày" },
  ] }], {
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
    const events = gin.batchesFor("real-llm-budget-run");
    const transcript = events.filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
    const calls = gin.tools.filter((call) => call.name === "suggest_itinerary").map((call) => JSON.parse(call.body));
    console.log(`REAL_LLM_PLANNING_TRANSCRIPT: ${transcript}`);
    console.log(`REAL_LLM_PLANNING_TOOL_CALLS: ${JSON.stringify(calls)}`);
    assert.ok(!events.some((event) => event.type === EventType.RUN_ERROR), JSON.stringify(events));
    assert.match(transcript, /ngân sách/i);
    assert.doesNotMatch(transcript, /mấy ngày|bao nhiêu ngày|ngày bắt đầu|khung giờ|mấy giờ|địa điểm/i);
    assert.equal(calls.length, 1, "the model must stop after the needs_input result and ask the user");
    assert.equal(calls[0].check, true);
    assert.equal(calls[0].days, 2);
    assert.equal(calls[0].budget_vnd, undefined);
  } finally {
    await runner.stop();
    await gin.close();
  }
});
