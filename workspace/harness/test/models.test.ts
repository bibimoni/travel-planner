import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { materializeAgentDir } from "../src/models.js";

test("models base URL resolves from env while apiKey stays environment-resolved", async () => {
  const source = fileURLToPath(new URL("../../../config/harness", import.meta.url));
  const modelID = "kimi-k3.1-pro";
  const generated = await materializeAgentDir(source, {
    LLM_BASE_URL: "https://llm.example.test/v1",
    LLM_API_KEY: "not-written-to-config",
  });
  const parsed = JSON.parse(await readFile(`${generated}/models.json`, "utf8"));
  assert.equal(parsed.providers.harmotrek.baseUrl, "https://llm.example.test/v1");
  assert.equal(parsed.providers.harmotrek.apiKey, "${LLM_API_KEY}");
  assert.equal(parsed.providers.harmotrek.models[0].id, modelID);
  assert.equal(parsed.providers.harmotrek.models[0].contextWindow, 262144);
  assert.equal(parsed.providers.harmotrek.models[0].maxTokens, 32768);
  const settings = JSON.parse(await readFile(`${generated}/settings.json`, "utf8"));
  assert.deepEqual(settings, { compaction: { enabled: false } });
  assert.equal(JSON.stringify(parsed).includes("not-written-to-config"), false);
});
