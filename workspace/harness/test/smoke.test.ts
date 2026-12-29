import assert from "node:assert/strict";
import { EventType } from "@ag-ui/core";
import { readFileSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import test from "node:test";
import { parse } from "yaml";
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
  config.agentDir = await materializeAgentDir(config.agentDir, config);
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
  config.agentDir = await materializeAgentDir(config.agentDir, config);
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

const conditionBounds = parse(readFileSync(resolve(new URL("..", import.meta.url).pathname, "..", "../config/api/config.yaml"), "utf8")).plans.conditions.effects;

/** The subset of Gin's inferred-condition validation that a model can get wrong. */
function inferenceErrors(inferred: any): Array<{ field: string; rule: string; message: string; got: unknown }> {
  const errors: Array<{ field: string; rule: string; message: string; got: unknown }> = [];
  for (const member of inferred?.members ?? []) for (const condition of member.conditions ?? []) for (const effect of condition.effects ?? []) {
    const bounds = conditionBounds[effect.kind];
    if (bounds && effect.value !== undefined && (effect.value < bounds.absolute[0] || effect.value > bounds.absolute[1])) {
      errors.push({ field: "inferred", rule: "OUT_OF_RANGE", got: effect.value, message: "Mức tác động vượt giới hạn cho phép; hãy chọn một mức nhẹ, vừa hoặc nặng hợp lý hơn." });
    }
    if (["fatigue_scale", "max_leg_minutes", "day_start"].includes(effect.kind) && effect.match !== undefined) {
      errors.push({ field: "inferred", rule: "MATCH_NOT_SUPPORTED", got: effect.match, message: "Tác động này áp dụng cho cả chuyến đi, không theo đặc điểm địa điểm; hãy bỏ match hoặc dùng value_factor, exclude hay avoid_hours cho địa điểm." });
    }
  }
  return errors;
}

test("real LLM turns đau gối, chịu nóng kém into bounded effects before solving", { skip: !optedIn, timeout: 300_000 }, async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const config = await loadConfig(resolve(root, "../config/harness/config.yaml"));
  config.runTimeoutMs = 275_000;
  const gin = await fakeGin([{ id: "real-llm-condition-run", token: "real-llm-condition-token", deadline: new Date(Date.now() + 280_000).toISOString(), messages: [
    { id: "condition-question", role: "user", content: "Tôi đau gối, chịu nóng kém. Lên lịch 2 ngày, bắt đầu 2026-12-20, ngân sách 2.000.000 VND." },
  ] }], {
    suggestOutcome: (raw) => {
      const args = JSON.parse(raw);
      if (args.check === true && args.inferred === undefined) {
        return { status: 200, body: { success: true, data: {
          status: "needs_review",
          members: [{ user_id: "real-condition-member", name: "An", role: "leader", declaration_status: "confirmed", source: "member_requirement", fields: {}, notes: [
            { field: "condition", value: "đau gối, chịu nóng kém", source: "member_requirement" },
          ] }],
          fields: {}, required_places: [], preferred_places: [], conditions: [], warnings: [], unapplied: [], conflicts: [], missing_fields: [],
        } } };
      }
      if (args.check === true && args.inferred !== undefined) {
        // Mirror Gin's repairable checks (conditions.go) so the model must fix its own inference.
        const errors = inferenceErrors(args.inferred);
        if (errors.length > 0) {
          return { status: 200, body: { success: true, data: { status: "invalid", errors, known: {} } } };
        }
        // Like Gin since ticket 07: inferred conditions always go to the sender as one review form.
        const input = { ...args };
        delete input.check;
        return { status: 200, body: { success: true, data: { status: "needs_review", input, form: {
          kind: "plan_parameters", reason: "Kiểm tra tham số trước khi gợi ý.",
          questions: [{ id: "inferred.members.0.conditions.0.effects.0.level", prompt: "Mức ảnh hưởng của “đau gối, chịu nóng kém”", type: "choice",
            value: "vừa", source_label: "Suy ra từ ghi chú", options: ["nhẹ", "vừa", "nặng"].map((value) => ({ value, label: value })) }],
          places: [], warnings: [], unapplied: [], conflicts: [],
        } } } };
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
  config.agentDir = await materializeAgentDir(config.agentDir, config);
  const runner = new HarnessRunner(config, "service-token");
  try {
    await runner.start();
    await waitFor(() => gin.batchesFor("real-llm-condition-run").some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR), "real LLM condition run did not finish", 280_000);
    const events = gin.batchesFor("real-llm-condition-run");
    assert.ok(!events.some((event) => event.type === EventType.RUN_ERROR), JSON.stringify(events));
    const calls = gin.tools.filter((call) => call.name === "suggest_itinerary").map((call) => JSON.parse(call.body));
    const checks = calls.filter((call) => call.check === true);
    const inferenceChecks = checks.filter((call) => call.inferred !== undefined);
    assert.equal(checks.length - inferenceChecks.length, 1, "notes are read from one check without inference");
    assert.ok(inferenceChecks.length >= 1 && inferenceChecks.length <= 3, `inference repaired within two retries: ${JSON.stringify(inferenceChecks)}`);
    const inferred = inferenceChecks.at(-1)?.inferred;
    assert.deepEqual(inferenceErrors(inferred), [], "the final inference passes Gin's checks");
    assert.ok(inferred && Array.isArray(inferred.members) && Array.isArray(inferred.unapplied), JSON.stringify(calls));
    console.log(`REAL_LLM_CONDITION_INPUT: ${JSON.stringify(inferred)}`);
    const effects = inferred.members.flatMap((member: any) => {
      assert.equal(member.member, "real-condition-member");
      return member.conditions.flatMap((condition: any) => condition.effects);
    });
    // Assert the contract, not one encoding: the model may pick any kind that carries the meaning.
    const isPlaceEffect = (effect: any) => ["value_factor", "exclude", "avoid_hours"].includes(effect.kind);
    const touches = (effect: any, tag: string) => isPlaceEffect(effect) && effect.match?.tags_any?.includes(tag);
    assert.ok(effects.length > 0, "the notes produce at least one typed effect");
    assert.ok(effects.some((effect: any) => ["fatigue_scale", "max_leg_minutes"].includes(effect.kind) || touches(effect, "steep")),
      `the sore knee has a mobility effect: ${JSON.stringify(effects)}`);
    assert.ok(effects.some((effect: any) => touches(effect, "outdoor") || effect.when?.factor === "heat"),
      `poor heat tolerance acts on outdoor places or on hot days: ${JSON.stringify(effects)}`);
    const apiConfig = parse(await readFile(resolve(root, "../config/api/config.yaml"), "utf8"));
    const bounds = apiConfig.plans.conditions.effects;
    const allowedTags = new Set(apiConfig.plans.defaults.place_tags.map((rule: any) => rule.tag));
    for (const effect of effects) {
      if (isPlaceEffect(effect)) {
        assert.ok(effect.match?.tags_any?.length && effect.match.tags_any.every((tag: string) => allowedTags.has(tag)), `whitelisted place match: ${JSON.stringify(effect)}`);
      } else {
        assert.equal(effect.match, undefined, `member-wide effect has no place match: ${JSON.stringify(effect)}`);
      }
      if (!["fatigue_scale", "value_factor", "max_leg_minutes", "day_start"].includes(effect.kind)) continue;
      const range = bounds[effect.kind]?.levels?.[effect.level];
      assert.ok(range, `known kind and level: ${JSON.stringify(effect)}`);
      // value is optional (Gin fills the midpoint); its absolute bounds are checked by inferenceErrors.
    }
    const asks = events.filter((event) => event.type === EventType.TOOL_CALL_START && event.toolCallName === "ask_user");
    const askArgs = asks.map((ask) => events.filter((event) => event.type === EventType.TOOL_CALL_ARGS && event.toolCallId === ask.toolCallId).map((event) => event.delta).join(""));
    assert.equal(asks.length, 1, `the inferred conditions go to the sender as exactly one review form: ${askArgs.join(" | ")}`);
    assert.ok(!calls.some((call) => call.check === false), "no solve before the sender confirms");
  } finally {
    await runner.stop();
    await gin.close();
  }
});
