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
  const gin = await fakeGin([{ id: "real-llm-run", token: "real-llm-run-token", messages: [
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
