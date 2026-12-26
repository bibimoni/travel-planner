import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { createServer } from "node:http";
import { resolve } from "node:path";
import test from "node:test";
import ginTools, { asksForm } from "../src/gin-tools.js";
import { callGinTool, HTTPStatusError } from "../src/gin.js";

const bodies = {
  unprocessable: {
    success: false,
    code: "INVALID_INPUT",
    message: "Một số thông tin chưa hợp lệ.",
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
  not_found: {
    success: true,
    data: {
      status: "not_found",
      reason: "NOT_FOUND_IN_TIME",
      detail: "Chưa tìm được phương án trong thời gian cho phép. Có thể thử với ngân sách 620.000 VND.",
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
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  return tools.get("suggest_itinerary").execute("call-1", { days: 2 }, AbortSignal.timeout(1000));
}

test("a Gin 422 body reaches the model with field names intact", async (t) => {
  const result = await toolResult(t, bodies.unprocessable, 422);
  const text = JSON.parse(result.content[0].text);
  assert.deepEqual(text, {
    status: "error",
    code: "INVALID_INPUT",
    message: "Một số thông tin chưa hợp lệ.",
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

test("a not_found body reaches the model with relax options intact", async (t) => {
  const result = await toolResult(t, bodies.not_found);
  const text = JSON.parse(result.content[0].text);
  assert.deepEqual(text, bodies.not_found.data);
  assert.equal(text.status, "not_found");
  assert.equal(text.reason, "NOT_FOUND_IN_TIME");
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

test("ask_user is a non-blocking form tool that aborts after reporting the call", async () => {
  process.env.HARNESS_API_URL = "http://127.0.0.1:1";
  process.env.AGENT_RUN_TOKEN = "run-token";
  process.env.HARNESS_TOOL_TIMEOUT_MS = "1000";
  process.env.HARNESS_MAX_TOOL_CALLS = "1";
  process.env.HARNESS_ASK_USER_MAX_QUESTIONS = "1";
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const tool = tools.get("ask_user");
  let aborts = 0;
  const result = await tool.execute("question-1", {
    questions: [{ id: "budget", prompt: "Ngân sách?", type: "vnd", required: true }],
  }, undefined, undefined, {
    abort: () => { aborts += 1; },
    ui: { input: () => { throw new Error("blocking dialogs are forbidden"); } },
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(aborts, 1);
  assert.equal(result.details.status, "pending");
  await assert.rejects(tool.execute("question-2", { questions: [
    { id: "days", prompt: "Số ngày?", type: "integer" },
    { id: "budget", prompt: "Ngân sách?", type: "vnd" },
  ] }, undefined, undefined, { abort: () => {} }), /tool calls|limit/i);
});

test("ask_user rejects more than the configured number of questions", async () => {
  process.env.HARNESS_API_URL = "http://127.0.0.1:1";
  process.env.AGENT_RUN_TOKEN = "run-token";
  process.env.HARNESS_TOOL_TIMEOUT_MS = "1000";
  process.env.HARNESS_MAX_TOOL_CALLS = "8";
  process.env.HARNESS_ASK_USER_MAX_QUESTIONS = "1";
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  await assert.rejects(tools.get("ask_user").execute("question-1", { questions: [
    { id: "days", prompt: "Số ngày?", type: "integer" },
    { id: "budget", prompt: "Ngân sách?", type: "vnd" },
  ] }, undefined, undefined, { abort: () => {} }), /at most 1 question/i);
});

test("adjust_itinerary asks Gin's own route", async (t) => {
  const paths: string[] = [];
  const originalFetch = globalThis.fetch;
  globalThis.fetch = (async (url: any) => {
    paths.push(new URL(url).pathname);
    return Response.json({ success: true, data: { plan_id: "p" } });
  }) as typeof fetch;
  t.after(() => { globalThis.fetch = originalFetch; });
  assert.deepEqual(await callGinTool("http://gin.test", "token", "adjust_itinerary", {}, 1000), { plan_id: "p" });
  assert.deepEqual(paths, ["/api/v1/agent/adjust-itinerary"]);
});

test("suggest_itinerary exposes the requested plan count", () => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const schema = tools.get("suggest_itinerary").parameters;
  assert.equal(schema.properties.plan_count.type, "integer");
});

test("suggest_itinerary takes a shortlist and a part of a plan, but no times or prices", () => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const { properties } = tools.get("suggest_itinerary").parameters;
  assert.equal(properties.place_ids.items.type, "string");
  assert.deepEqual([properties.plan_id.type, properties.from_day.type, properties.to_day.type], ["string", "integer", "integer"]);
  assert.deepEqual(Object.keys(properties).filter((name) => /arrive|depart|price|cost|time/.test(name)), []);
});

test("suggest_itinerary takes the limits for the rest of a running trip", () => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const { rest, lighter, max_stops_per_day, day_start, pace } = tools.get("suggest_itinerary").parameters.properties;
  assert.deepEqual([rest.type, lighter.type, max_stops_per_day.type, day_start.type], ["boolean", "boolean", "integer", "string"]);
  assert.deepEqual(pace.anyOf.map((value: any) => value.const), ["relaxed", "normal", "fast"]);
});

test("suggest_itinerary knows the ways of travelling Gin accepts", () => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const { travel_modes, own_vehicle, own_vehicle_days } = tools.get("suggest_itinerary").parameters.properties;
  assert.deepEqual(travel_modes.items.anyOf.map((mode: any) => mode.const), ["walk", "motorbike", "car"]);
  assert.deepEqual(own_vehicle.anyOf.map((mode: any) => mode.const), ["own_motorbike", "own_car"]);
  assert.equal(own_vehicle_days.items.type, "integer");
});

test("suggest_itinerary accepts exactly six typed condition effects", () => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const schema = tools.get("suggest_itinerary").parameters;
  assert.ok(schema.properties.inferred);
  assert.ok(schema.properties.external_factors);
  assert.ok(schema.properties.max_leg_minutes);
  const effect = schema.properties.inferred.properties.members.items.properties.conditions.items.properties.effects.items;
  const variants = new Map(effect.anyOf.map((variant: any) => [variant.properties.kind.const, variant]));
  assert.deepEqual(new Set(variants.keys()), new Set([
    "fatigue_scale", "value_factor", "exclude", "avoid_hours", "max_leg_minutes", "day_start",
  ]));
  for (const [kind, variant] of variants as Map<string, any>) {
    assert.ok(variant.description, `${kind} explains what it does`);
    assert.equal(variant.required.includes("value"), false, `${kind}: value is optional so Gin can fill a midpoint`);
  }
  for (const kind of ["fatigue_scale", "max_leg_minutes", "day_start"]) {
    assert.equal((variants.get(kind) as any).properties.match, undefined, `${kind} is member-wide and takes no place match`);
  }
  for (const kind of ["value_factor", "exclude", "avoid_hours"]) {
    assert.ok((variants.get(kind) as any).required.includes("match"), `${kind} needs a place match`);
  }
  assert.ok((variants.get("avoid_hours") as any).required.includes("hours"));
});

test("planning instructions preserve plan_count and report N/M on a shortfall", async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const [system, skill] = await Promise.all([
    readFile(resolve(root, "../config/harness/SYSTEM.md"), "utf8"),
    readFile(resolve(root, "../config/harness/skills/suggest-itinerary/SKILL.md"), "utf8"),
  ]);
  for (const text of [system, skill]) {
    assert.match(text, /plan_count/);
    assert.match(text, /tìm được N\/M/);
  }
});

test("planning instructions handle the merged parameter review outcome", async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const skill = await readFile(resolve(root, "../config/harness/skills/suggest-itinerary/SKILL.md"), "utf8");
  assert.match(skill, /needs_review/);
  assert.match(skill, /check: false/);
});

test("planning instructions read notes once and keep internal effects out of prose", async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const [system, skill] = await Promise.all([
    readFile(resolve(root, "../config/harness/SYSTEM.md"), "utf8"),
    readFile(resolve(root, "../config/harness/skills/suggest-itinerary/SKILL.md"), "utf8"),
  ]);
  for (const text of [system, skill]) {
    assert.match(text, /inferred/);
    assert.match(text, /unapplied/);
    assert.match(text, /một lần/);
    assert.match(text, /tên trường/);
    assert.match(text, /không đưa.*con số/i);
    assert.match(text, /conflict/);
  }
});

test("plan review forms preserve prefills, sources, notices and decimal leg limits", () => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const ask = tools.get("ask_user").parameters.properties;
  const question = ask.questions.items.properties;
  for (const field of ["value", "source", "source_label", "read_only"]) {
    assert.ok(question[field], `ask_user question ${field}`);
  }
  assert.ok(question.type.anyOf.some((type: any) => type.const === "number"));
  for (const field of ["kind", "places", "warnings", "unapplied", "conflicts"]) {
    assert.ok(ask[field], `ask_user ${field}`);
  }
  assert.equal(tools.get("suggest_itinerary").parameters.properties.confirmed, undefined,
    "Gin alone confirms; the model has no flag for it");
});

test("planning instructions leave the form to Gin and let Gin confirm its answered values", async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const [system, skill] = await Promise.all([
    readFile(resolve(root, "../config/harness/SYSTEM.md"), "utf8"),
    readFile(resolve(root, "../config/harness/skills/suggest-itinerary/SKILL.md"), "utf8"),
  ]);
  for (const text of [system, skill]) {
    assert.match(text, /plan_parameters/);
    assert.match(text, /form/);
    assert.doesNotMatch(text, /confirmed: true/);
    assert.match(text, /Gin.*xác nhận/i);
    assert.match(text, /check: false/);
    assert.match(text, /Gin tự gửi form/);
    assert.doesNotMatch(text, /chuyển nguyên form|ĐÚNG MỘT `ask_user` với nguyên object/);
    assert.match(text, /value/);
  }
});

test("410 remains terminal instead of becoming a model tool result", async (t) => {
  await assert.rejects(toolResult(t, { success: false, code: "RUN_GONE", message: "gone" }, 410), (error) => {
    assert.ok(error instanceof HTTPStatusError);
    assert.equal(error.status, 410);
    return true;
  });
});

test("a suggest_itinerary form pauses the run; a result without one does not", () => {
  assert.equal(asksForm({ status: "needs_review", form: { kind: "plan_parameters", questions: [] } }), true);
  assert.equal(asksForm({ status: "ready", input: {} }), false);
  assert.equal(asksForm({ status: "ready", form: null }), false);
  assert.equal(asksForm(undefined), false);
});

test("draft_trip pauses on Gin's form and tells the model never to make up a flight", async (t) => {
  const tools = new Map<string, any>();
  ginTools({ on: () => {}, registerTool: (tool: any) => tools.set(tool.name, tool) } as any);
  const tool = tools.get("draft_trip");
  assert.match(tool.description, /Never make up a flight number, a time or a price/);
  const { stays, transfers } = tool.parameters.properties;
  assert.deepEqual(stays.items.required, ["destination", "days"]);
  assert.deepEqual(transfers.items.properties.mode.anyOf.map((mode: any) => mode.const), ["flight", "train", "coach"]);
  for (const field of ["code", "depart_at", "arrive_at", "price_vnd"]) {
    assert.match(transfers.items.properties[field].description, /only when the sender said it/, field);
  }
  assert.equal(tools.get("suggest_itinerary").parameters.properties.outline.type, "boolean");
  const skip = tools.get("suggest_itinerary").parameters.properties;
  assert.equal(skip.skip_destination.type, "string");
  assert.deepEqual(skip.free_days.anyOf.map((value: any) => value.const), ["stay_longer", "go_on_early", "go_home"]);
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  for (const file of ["SYSTEM.md", "skills/suggest-itinerary/SKILL.md"]) {
    const text = await readFile(resolve(root, "../config/harness", file), "utf8");
    assert.match(text, /draft_trip/);
    assert.match(text, /trip_outline/);
    assert.match(text, /outline: true/);
    assert.match(text, /skip_destination/);
  }
});
