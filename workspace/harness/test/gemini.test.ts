import assert from "node:assert/strict";
import test from "node:test";
import { adaptForGemini } from "../src/gemini.js";

const gemini = "https://generativelanguage.googleapis.com/v1beta/openai";
const payload = {
  store: false,
  messages: [
    { role: "user", content: "hi" },
    { role: "assistant", tool_calls: [{ id: "a" }, { id: "b" }] },
  ],
};

test("Gemini payload drops store and signs the first tool call of a step", () => {
  const adapted = adaptForGemini(payload, gemini) as typeof payload & { messages: any[] };
  assert.equal("store" in adapted, false);
  assert.equal(adapted.messages[1].tool_calls[0].extra_content.google.thought_signature, "skip_thought_signature_validator");
  assert.deepEqual(adapted.messages[1].tool_calls[1], { id: "b" });
  assert.equal("extra_content" in payload.messages[1]!.tool_calls![0]!, false);
});

test("other providers keep Pi's payload", () => {
  assert.equal(adaptForGemini(payload, "https://api.openai.com/v1"), undefined);
});
