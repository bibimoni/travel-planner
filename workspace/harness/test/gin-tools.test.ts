import assert from "node:assert/strict";
import { createServer } from "node:http";
import test from "node:test";
import ginTools from "../src/gin-tools.js";
import { HTTPStatusError } from "../src/gin.js";

const bodies = {
  unprocessable: {
    success: false,
    code: "INVALID_INPUT",
    message: "Some fields are not valid.",
    errors: { budget_vnd: "REQUIRED" },
  },
  infeasible: {
    success: true,
    data: {
      status: "infeasible",
      reason: "BUDGET_TOO_LOW",
      detail: "Cần ít nhất 620.000 VND",
      relax: [{ field: "budget_vnd", to: 620000 }],
    },
  },
};

async function toolResult(t: test.TestContext, responseBody: unknown, responseStatus = 200) {
  const server = createServer((_request, response) => {
    response.writeHead(responseStatus, { "content-type": "application/json" });
    response.end(JSON.stringify(responseBody));
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => new Promise<void>((resolve, reject) => server.close((error) => error ? reject(error) : resolve())));
  const address = server.address();
  assert.ok(address && typeof address === "object");
  process.env.HARNESS_API_URL = `http://127.0.0.1:${address.port}`;
  process.env.AGENT_RUN_TOKEN = "run-token";
  process.env.HARNESS_TOOL_TIMEOUT_MS = "1000";
  process.env.HARNESS_MAX_TOOL_CALLS = "8";

  const tools = new Map<string, any>();
  ginTools({ registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  return tools.get("suggest_itinerary").execute("call-1", { days: 2 }, AbortSignal.timeout(1000));
}

test("a Gin 422 body reaches the model with field names intact", async (t) => {
  const result = await toolResult(t, bodies.unprocessable, 422);
  const text = JSON.parse(result.content[0].text);
  assert.deepEqual(text, {
    status: "error",
    code: "INVALID_INPUT",
    message: "Some fields are not valid.",
    errors: { budget_vnd: "REQUIRED" },
  });
  assert.deepEqual(result.details, text);
});

test("an infeasible body reaches the model with relax fields intact", async (t) => {
  const result = await toolResult(t, bodies.infeasible);
  const text = JSON.parse(result.content[0].text);
  assert.deepEqual(text, bodies.infeasible.data);
  assert.equal(text.relax[0]!.field, "budget_vnd");
  assert.equal(text.relax[0]!.to, 620000);
  assert.deepEqual(result.details, text);
});

test("a server fault keeps Gin's code and message", async (t) => {
  const result = await toolResult(t, { success: false, code: "ASSISTANT_UNAVAILABLE", message: "solver timeout" }, 503);
  assert.deepEqual(JSON.parse(result.content[0].text), {
    status: "error", code: "ASSISTANT_UNAVAILABLE", message: "solver timeout",
  });
});

test("410 remains terminal instead of becoming a model tool result", async (t) => {
  await assert.rejects(toolResult(t, { success: false, code: "RUN_GONE", message: "gone" }, 410), (error) => {
    assert.ok(error instanceof HTTPStatusError);
    assert.equal(error.status, 410);
    return true;
  });
});
