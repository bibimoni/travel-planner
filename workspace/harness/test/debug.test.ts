import assert from "node:assert/strict";
import test from "node:test";
import { debugLines } from "../src/debug.js";

test("a developer reads the thinking, the tool calls and their results", () => {
  const read = (event: unknown) => debugLines(event as Parameters<typeof debugLines>[0]);

  assert.deepEqual(read({ type: "message_end", message: { role: "assistant", content: [
    { type: "thinking", thinking: "Cần số ngày." },
    { type: "toolCall", id: "1", name: "faq", arguments: { q: "vé" } },
    { type: "text", text: "Chào bạn" },
  ] } }), ["[THINKING]\nCần số ngày.", '[TOOL CALL] faq\n{\n  "q": "vé"\n}', "[ANSWER]\nChào bạn"]);
  assert.deepEqual(read({ type: "tool_execution_end", toolName: "faq", isError: true,
    result: { content: [{ type: "text", text: "hỏng" }] } }), ["[TOOL RESULT] faq (error)\nhỏng"]);
  assert.deepEqual(read({ type: "turn_start" }), []);
});
