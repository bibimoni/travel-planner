import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { materializeAgentDir } from "../src/models.js";

const source = fileURLToPath(new URL("../../../config/harness", import.meta.url));
const env = {
  LLM_BASE_URL: "https://llm.example.test/v1",
  LLM_API_KEY: "not-written-to-config",
};
const selection = { provider: "harmotrek", model: "kimi-k3.1-pro", httpTimeoutMs: 1_000 };

test("models base URL resolves from env while apiKey stays environment-resolved", async () => {
  let validationURL = "";
  let authorization = "";
  const generated = await materializeAgentDir(source, selection, env, async (input, init) => {
    validationURL = String(input);
    authorization = new Headers(init?.headers).get("Authorization") ?? "";
    return Response.json({ data: [{ id: selection.model }] });
  });
  const parsed = JSON.parse(await readFile(`${generated}/models.json`, "utf8"));
  assert.equal(validationURL, "https://llm.example.test/v1/models");
  assert.equal(authorization, "Bearer not-written-to-config");
  assert.equal(parsed.providers.harmotrek.baseUrl, "https://llm.example.test/v1");
  assert.equal(parsed.providers.harmotrek.apiKey, "${LLM_API_KEY}");
  assert.equal(parsed.providers.harmotrek.models[0].id, selection.model);
  assert.equal(parsed.providers.harmotrek.models[0].contextWindow, 262144);
  assert.equal(parsed.providers.harmotrek.models[0].maxTokens, 32768);
  const settings = JSON.parse(await readFile(`${generated}/settings.json`, "utf8"));
  assert.deepEqual(settings, { compaction: { enabled: false } });
  assert.equal(JSON.stringify(parsed).includes("not-written-to-config"), false);
});

test("an undeclared model is rejected before querying the gateway", async () => {
  let requested = false;
  await assert.rejects(materializeAgentDir(source, { ...selection, model: "undeclared-model" }, env, async () => {
    requested = true;
    return Response.json({ data: [] });
  }), /Model harmotrek\/undeclared-model is not declared in models\.json/);
  assert.equal(requested, false);
});

test("a declared model missing from the gateway is rejected", async () => {
  const deepseek = { ...selection, model: "deepseek-v4.1-flash" };
  await assert.rejects(materializeAgentDir(source, deepseek, env, async () => {
    return Response.json({ data: [{ id: selection.model }] });
  }), /Model harmotrek\/deepseek-v4\.1-flash is not available from the configured LLM gateway/);
});

test("gateway validation failures include the HTTP status", async () => {
  await assert.rejects(materializeAgentDir(source, selection, env, async () => {
    return Response.json({ error: "unavailable" }, { status: 503 });
  }), /Validation of harmotrek\/kimi-k3\.1-pro returned HTTP 503/);
});
