import { type ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { Type } from "typebox";
import { callGinTool } from "./gin.js";

// One variant per kind so the schema itself states each kind's meaning and fields: member-wide
// kinds take no place match, place kinds require one (Gin rejects anything else).
const level = Type.Union([Type.Literal("nhẹ"), Type.Literal("vừa"), Type.Literal("nặng")]);
const placeMatch = Type.Object({ tags_any: Type.Array(Type.String(), { minItems: 1 }) },
  { description: "Đặc điểm địa điểm bị ảnh hưởng (tag được phép)." });
const effectCommon = {
  when: Type.Optional(Type.Object({ factor: Type.String() }, { description: "Chỉ áp dụng khi yếu tố bên ngoài này xảy ra, ví dụ heat hoặc cold." })),
  why: Type.Optional(Type.String()),
};
const conditionEffect = Type.Union([
  Type.Object({ kind: Type.Literal("fatigue_scale"), level, value: Type.Optional(Type.Number()), ...effectCommon },
    { description: "Giảm sức chịu đựng chung của thành viên trong cả ngày; không gắn với địa điểm nên không có match." }),
  Type.Object({ kind: Type.Literal("max_leg_minutes"), level, value: Type.Optional(Type.Number()), ...effectCommon },
    { description: "Giới hạn thời gian mỗi chặng di chuyển cho cả nhóm; không có match." }),
  Type.Object({ kind: Type.Literal("value_factor"), match: placeMatch, level, value: Type.Optional(Type.Number()), ...effectCommon },
    { description: "Giảm mức phù hợp của các địa điểm có đặc điểm trong match với thành viên này." }),
  Type.Object({ kind: Type.Literal("exclude"), match: placeMatch, ...effectCommon },
    { description: "Loại hẳn các địa điểm có đặc điểm trong match khỏi lịch trình của cả nhóm." }),
  Type.Object({ kind: Type.Literal("avoid_hours"), match: placeMatch,
    hours: Type.Tuple([Type.Integer(), Type.Integer()], { description: "[giờ bắt đầu, giờ kết thúc] trong cùng một ngày." }), ...effectCommon },
    { description: "Không ghé các địa điểm có đặc điểm trong match trong khung giờ này." }),
]);

const inferredConditions = Type.Object({
  members: Type.Array(Type.Object({
    member: Type.String(),
    conditions: Type.Array(Type.Object({
      quote: Type.String(),
      label: Type.String(),
      effects: Type.Array(conditionEffect),
    })),
  })),
  unapplied: Type.Array(Type.Object({ quote: Type.String(), why: Type.String() })),
});

function runConfig() {
  const token = process.env.AGENT_RUN_TOKEN;
  const apiUrl = process.env.HARNESS_API_URL;
  const timeoutMs = Number(process.env.HARNESS_TOOL_TIMEOUT_MS);
  const maxToolCalls = Number(process.env.HARNESS_MAX_TOOL_CALLS);
  if (!token || !apiUrl || !Number.isSafeInteger(timeoutMs) || timeoutMs <= 0 || !Number.isSafeInteger(maxToolCalls) || maxToolCalls <= 0) {
    throw new Error("This run is missing its Gin endpoint, run token, or tool timeout");
  }
  return { token, apiUrl, timeoutMs, maxToolCalls };
}

export default function ginTools(pi: ExtensionAPI) {
  let calls = 0;
  const reserveCall = (limit: number) => {
    calls += 1;
    if (calls > limit) throw new Error(`The assistant exceeded the limit of ${limit} tool calls.`);
  };
  pi.registerTool({
    name: "ask_user",
    label: "Ask the sender for typed answers",
    description: "Ask for clarification, choices, or confirmation in one browser form. Use this instead of a prose question whenever the answer is typed or has fixed options.",
    parameters: Type.Object({
      questions: Type.Array(Type.Object({
        id: Type.String({ minLength: 1 }),
        prompt: Type.String({ minLength: 1 }),
        type: Type.Union([
          Type.Literal("text"), Type.Literal("integer"), Type.Literal("vnd"), Type.Literal("number"),
          Type.Literal("date"), Type.Literal("time"), Type.Literal("choice"),
          Type.Literal("multi_choice"), Type.Literal("confirm"), Type.Literal("place"),
        ]),
        required: Type.Optional(Type.Boolean()),
        options: Type.Optional(Type.Array(Type.Object({ value: Type.String(), label: Type.String() }))),
        min: Type.Optional(Type.Number()), max: Type.Optional(Type.Number()),
        value: Type.Optional(Type.Any()),
        source: Type.Optional(Type.String()),
        source_label: Type.Optional(Type.String()),
        read_only: Type.Optional(Type.Boolean()),
      }), { minItems: 1 }),
      reason: Type.Optional(Type.String()),
      kind: Type.Optional(Type.String()),
      places: Type.Optional(Type.Array(Type.Object({
        place_id: Type.String(), name: Type.String(), source: Type.String(), source_label: Type.String(),
        required: Type.Optional(Type.Boolean()), preferred: Type.Optional(Type.Boolean()),
      }))),
      warnings: Type.Optional(Type.Array(Type.Object({ text: Type.String(), quote: Type.Optional(Type.String()) }))),
      unapplied: Type.Optional(Type.Array(Type.Object({ text: Type.String(), quote: Type.Optional(Type.String()) }))),
      conflicts: Type.Optional(Type.Array(Type.Object({ text: Type.String(), quote: Type.Optional(Type.String()) }))),
    }),
    async execute(_toolCallId, params, _signal, _onUpdate, ctx) {
      const config = runConfig();
      reserveCall(config.maxToolCalls);
      const limit = Number(process.env.HARNESS_ASK_USER_MAX_QUESTIONS);
      if (!Number.isSafeInteger(limit) || limit <= 0) throw new Error("This run is missing its ask_user question limit");
      if (params.questions.length > limit) throw new Error(`ask_user accepts at most ${limit} question${limit === 1 ? "" : "s"} per call.`);
      setImmediate(() => ctx.abort());
      const details = { status: "pending" };
      return { content: [{ type: "text", text: JSON.stringify(details) }], details };
    },
  });

  pi.registerTool({
    name: "faq",
    label: "HarmoTrek FAQ and policies",
    description: "Read HarmoTrek's own FAQ, terms, and privacy pages, including links to cite.",
    parameters: Type.Object({ q: Type.Optional(Type.String({ description: "Question or keywords to look up" })) }),
    async execute(_toolCallId, params, signal) {
      const config = runConfig();
      reserveCall(config.maxToolCalls);
      const data = await callGinTool(config.apiUrl, config.token, "faq", params, config.timeoutMs, signal);
      return { content: [{ type: "text", text: JSON.stringify(data) }], details: data };
    },
  });

  pi.registerTool({
    name: "suggest_itinerary",
    label: "Suggest a solver-checked itinerary",
    description: "Plan a trip itinerary whenever a member wants one, however they phrase it (they never name this tool). First call with check: true and everything the member already said. When Gin needs input or a review, it shows its own form to the member and the run pauses for their answer. Never invent feasibility or itinerary details yourself.",
    parameters: Type.Object({
      check: Type.Optional(Type.Boolean({ description: "Validate only; always use true before the real solve" })),
      days: Type.Optional(Type.Integer({ description: "Trip duration in days: \"3 ngày 2 đêm\" → 3; a single named date or \"đi trong ngày\" → 1" })),
      plan_count: Type.Optional(Type.Integer({ description: "Number of distinct itinerary options requested by the sender; omit for one" })),
      start_date: Type.Optional(Type.String({ description: "First trip date, YYYY-MM-DD; resolve relative dates (ngày mai, cuối tuần này, tuần sau) from today's date in the trip context" })),
      budget_vnd: Type.Optional(Type.Integer({ description: "Total budget in VND: \"1tr5\"/\"1,5 triệu\" → 1500000, \"500k\" → 500000" })),
      max_leg_minutes: Type.Optional(Type.Number({ description: "Longest travel leg in minutes" })),
      inferred: Type.Optional(inferredConditions),
      external_factors: Type.Optional(Type.Record(Type.String(), Type.Any())),
      must_visit: Type.Optional(Type.Array(Type.String(), { description: "Names of specific places the member insists on visiting (e.g. \"Nhà tù Hỏa Lò\"). Never the planning area, a district/city, \"phố cổ\", or a category like \"bảo tàng\"" })),
      avoid: Type.Optional(Type.Array(Type.String(), { description: "Names of specific places the member wants left out. Never an area or a category like \"bảo tàng\"" })),
    }),
    async execute(_toolCallId, params, signal, _onUpdate, ctx) {
      const config = runConfig();
      reserveCall(config.maxToolCalls);
      const data = await callGinTool(config.apiUrl, config.token, "suggest_itinerary", params, config.timeoutMs, signal);
      // Gin shows its review form to the sender itself; the run waits for the answer.
      if (asksForm(data)) setImmediate(() => ctx.abort());
      return { content: [{ type: "text", text: JSON.stringify(data) }], details: data };
    },
  });

  pi.registerTool({
    name: "adjust_itinerary",
    label: "Preview changes to the itinerary in force",
    description: "Use when a member wants to change the itinerary the trip is following: running late, a place is closed, people are tired, bad weather. Call it with no arguments for the current time and the stops that can still change, then with one stop for the checked alternatives. It only previews: the member sends the proposal to the group at send_link.",
    parameters: Type.Object({
      plan_id: Type.Optional(Type.String({ description: "plan_id of the previous result" })),
      day: Type.Optional(Type.Integer({ description: "day of the chosen stop" })),
      seq: Type.Optional(Type.Integer({ description: "seq of the chosen stop" })),
    }),
    async execute(_toolCallId, params, signal) {
      const config = runConfig();
      reserveCall(config.maxToolCalls);
      const data = await callGinTool(config.apiUrl, config.token, "adjust_itinerary", params, config.timeoutMs, signal);
      return { content: [{ type: "text", text: JSON.stringify(data) }], details: data };
    },
  });
}

/** A suggest_itinerary result carrying a form pauses the run until the sender answers it. */
export function asksForm(details: unknown): boolean {
  const form = (details as { form?: unknown } | undefined)?.form;
  return form !== undefined && form !== null;
}
